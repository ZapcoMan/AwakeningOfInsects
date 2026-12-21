"use client";

import { useCallback, useEffect, useState } from "react";

import { CheckIcon, CopyIcon, KeyRoundIcon, RefreshCwIcon, ShieldCheckIcon } from "lucide-react";
import { QRCodeSVG } from "qrcode.react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { localizedError } from "@/i18n/errors";
import { useLiveTranslation } from "@/i18n/use-live-translation";
import { api, type TwoFASetup, type TwoFAStatus } from "@/lib/api";

type ConfirmAction = "disable" | "regenerate";

// TwoFactorCard 管理管理员 TOTP 两步验证：生成二维码 -> 动态码确认启用（一次性展示恢复码）
// -> 支持重新生成恢复码或关闭。所有接口都不回显密钥或恢复码摘要。
export function TwoFactorCard() {
  const { t } = useLiveTranslation();
  const [status, setStatus] = useState<TwoFAStatus | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [loadError, setLoadError] = useState<unknown>(null);
  const [setup, setSetup] = useState<TwoFASetup | null>(null);
  const [enableCode, setEnableCode] = useState("");
  const [recoveryCodes, setRecoveryCodes] = useState<string[] | null>(null);
  const [busy, setBusy] = useState<"setup" | "enable" | "confirm" | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const [confirmAction, setConfirmAction] = useState<ConfirmAction | null>(null);
  const [confirmPassword, setConfirmPassword] = useState("");
  const [confirmCode, setConfirmCode] = useState("");

  const load = useCallback(async () => {
    setLoadError(null);
    try {
      const next = await api.twoFAStatus();
      setStatus({
        enabled: !!next?.enabled,
        pending: !!next?.pending,
        recovery_codes_remaining: Number(next?.recovery_codes_remaining) || 0,
      });
      setLoaded(true);
    } catch (err) {
      setLoadError(err);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function startSetup() {
    setBusy("setup");
    setActionError(null);
    try {
      const data = await api.twoFASetup();
      if (!data?.secret || !data?.otpauth_url) {
        throw new Error(t("settings.twoFactorReadFailed"));
      }
      setSetup(data);
      setEnableCode("");
      setRecoveryCodes(null);
    } catch (err) {
      setActionError(localizedError(err, t));
    } finally {
      setBusy(null);
    }
  }

  function cancelSetup() {
    setSetup(null);
    setEnableCode("");
    setActionError(null);
  }

  async function handleEnable(event: React.FormEvent) {
    event.preventDefault();
    setBusy("enable");
    setActionError(null);
    try {
      const result = await api.twoFAEnable(enableCode.trim());
      const codes = result?.recovery_codes ?? [];
      setSetup(null);
      setEnableCode("");
      setRecoveryCodes(codes);
      setCopied(false);
      setStatus({ enabled: true, pending: false, recovery_codes_remaining: codes.length });
      toast.success(t("settings.twoFactorEnabledToast"));
    } catch (err) {
      setActionError(localizedError(err, t));
    } finally {
      setBusy(null);
    }
  }

  function openConfirm(action: ConfirmAction) {
    setConfirmAction(action);
    setConfirmPassword("");
    setConfirmCode("");
    setActionError(null);
  }

  function closeConfirm() {
    if (busy === "confirm") return;
    setConfirmAction(null);
    setConfirmPassword("");
    setConfirmCode("");
    setActionError(null);
  }

  async function handleConfirm(event: React.FormEvent) {
    event.preventDefault();
    if (!confirmAction) return;
    setBusy("confirm");
    setActionError(null);
    try {
      if (confirmAction === "disable") {
        await api.twoFADisable(confirmPassword, confirmCode.trim());
        setStatus({ enabled: false, pending: false, recovery_codes_remaining: 0 });
        setRecoveryCodes(null);
        toast.success(t("settings.twoFactorDisabledToast"));
      } else {
        const result = await api.twoFARegenerateRecoveryCodes(confirmPassword, confirmCode.trim());
        const codes = result?.recovery_codes ?? [];
        setRecoveryCodes(codes);
        setCopied(false);
        setStatus((prev) => ({
          enabled: prev?.enabled ?? true,
          pending: prev?.pending ?? false,
          recovery_codes_remaining: codes.length,
        }));
        toast.success(t("settings.twoFactorRegeneratedToast"));
      }
      setConfirmAction(null);
      setConfirmPassword("");
      setConfirmCode("");
    } catch (err) {
      setActionError(localizedError(err, t));
    } finally {
      setBusy(null);
    }
  }

  async function copyRecoveryCodes() {
    if (!recoveryCodes || recoveryCodes.length === 0) return;
    try {
      await navigator.clipboard.writeText(recoveryCodes.join("\n"));
      setCopied(true);
      toast.success(t("settings.twoFactorCopied"));
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // 剪贴板不可用时仍可手动选择复制。
    }
  }

  const enabled = !!status?.enabled;

  return (
    <Card>
      <CardHeader>
        <div className="flex items-start justify-between gap-3">
          <div className="space-y-1">
            <CardTitle className="flex items-center gap-2">
              <ShieldCheckIcon className="size-4" />
              {t("settings.twoFactorTitle")}
            </CardTitle>
            <CardDescription>{t("settings.twoFactorHelp")}</CardDescription>
          </div>
          {loaded && status ? (
            <Badge variant={enabled ? "default" : "secondary"}>
              {enabled ? t("settings.twoFactorStatusOn") : t("settings.twoFactorStatusOff")}
            </Badge>
          ) : null}
        </div>
      </CardHeader>
      <CardContent>
        {!loaded && !loadError ? <p className="text-muted-foreground text-sm">{t("common.loading")}</p> : null}

        {loadError ? (
          <div className="space-y-2">
            <p role="alert" className="text-destructive text-sm">
              {t("settings.twoFactorActionFailed", { message: localizedError(loadError, t) })}
            </p>
            <Button type="button" variant="outline" size="sm" onClick={() => void load()}>
              {t("settings.reload")}
            </Button>
          </div>
        ) : null}

        {loaded && !loadError && recoveryCodes ? (
          <div className="space-y-3">
            <div className="space-y-1">
              <p className="font-medium text-sm">{t("settings.twoFactorRecoveryTitle")}</p>
              <p className="text-muted-foreground text-sm">{t("settings.twoFactorRecoveryHelp")}</p>
            </div>
            <div className="grid gap-1.5 rounded-lg border bg-muted/40 p-3 font-mono text-sm sm:grid-cols-2">
              {recoveryCodes.map((code) => (
                <code key={code} className="select-all">
                  {code}
                </code>
              ))}
            </div>
            <div className="flex flex-wrap gap-2">
              <Button type="button" variant="outline" size="sm" onClick={() => void copyRecoveryCodes()}>
                {copied ? <CheckIcon data-icon="inline-start" /> : <CopyIcon data-icon="inline-start" />}
                {t("settings.twoFactorCopy")}
              </Button>
              <Button
                type="button"
                size="sm"
                onClick={() => {
                  setRecoveryCodes(null);
                  setCopied(false);
                }}
              >
                {t("settings.twoFactorSaved")}
              </Button>
            </div>
          </div>
        ) : null}

        {loaded && !loadError && !recoveryCodes && setup ? (
          <div className="space-y-4">
            <p className="text-muted-foreground text-sm">{t("settings.twoFactorScan")}</p>
            <div className="flex flex-col gap-4 sm:flex-row sm:items-start">
              <div className="w-fit rounded-lg bg-white p-3 shadow-xs">
                <QRCodeSVG value={setup.otpauth_url} size={168} level="M" marginSize={0} />
              </div>
              <div className="min-w-0 flex-1 space-y-3">
                <p className="text-muted-foreground text-xs">
                  {setup.issuer} · {setup.account}
                </p>
                <div className="space-y-1">
                  <p className="font-medium text-xs">{t("settings.twoFactorSecret")}</p>
                  <code className="block break-all rounded-md border bg-muted/40 px-2 py-1.5 font-mono text-xs">
                    {setup.secret}
                  </code>
                </div>
                <form onSubmit={handleEnable} className="flex flex-col gap-2 sm:flex-row sm:items-end">
                  <Field className="flex-1">
                    <FieldLabel htmlFor="two-factor-enable-code">{t("settings.twoFactorCode")}</FieldLabel>
                    <Input
                      id="two-factor-enable-code"
                      value={enableCode}
                      onChange={(event) => setEnableCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
                      placeholder={t("settings.twoFactorCodePlaceholder")}
                      inputMode="numeric"
                      autoComplete="one-time-code"
                      maxLength={6}
                      className="font-mono tracking-widest"
                    />
                  </Field>
                  <div className="flex gap-2">
                    <Button type="submit" size="sm" disabled={busy !== null || enableCode.length !== 6}>
                      {busy === "enable" ? t("settings.twoFactorWorking") : t("settings.twoFactorEnable")}
                    </Button>
                    <Button type="button" variant="ghost" size="sm" onClick={cancelSetup} disabled={busy !== null}>
                      {t("settings.twoFactorCancel")}
                    </Button>
                  </div>
                </form>
              </div>
            </div>
          </div>
        ) : null}

        {loaded && !loadError && !recoveryCodes && !setup && enabled ? (
          <div className="space-y-3">
            <p className="text-muted-foreground text-sm">
              {status && status.recovery_codes_remaining > 0
                ? t("settings.twoFactorRecoveryRemaining", { remaining: status.recovery_codes_remaining })
                : t("settings.twoFactorRecoveryNone")}
            </p>
            <div className="flex flex-wrap gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => openConfirm("regenerate")}
                disabled={busy !== null}
              >
                <RefreshCwIcon data-icon="inline-start" />
                {t("settings.twoFactorRegenerate")}
              </Button>
              <Button
                type="button"
                variant="destructive"
                size="sm"
                onClick={() => openConfirm("disable")}
                disabled={busy !== null}
              >
                {t("settings.twoFactorDisable")}
              </Button>
            </div>
          </div>
        ) : null}

        {loaded && !loadError && !recoveryCodes && !setup && !enabled ? (
          <Button type="button" size="sm" onClick={() => void startSetup()} disabled={busy !== null}>
            <KeyRoundIcon data-icon="inline-start" />
            {busy === "setup" ? t("settings.twoFactorWorking") : t("settings.twoFactorStart")}
          </Button>
        ) : null}

        {actionError && !confirmAction ? (
          <p role="alert" className="mt-3 text-destructive text-sm">
            {actionError}
          </p>
        ) : null}
      </CardContent>

      <Dialog
        open={confirmAction !== null}
        onOpenChange={(open) => {
          if (!open) closeConfirm();
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {confirmAction === "disable"
                ? t("settings.twoFactorConfirmDisableTitle")
                : t("settings.twoFactorConfirmRegenerateTitle")}
            </DialogTitle>
            <DialogDescription>{t("settings.twoFactorConfirmHint")}</DialogDescription>
          </DialogHeader>
          <form onSubmit={handleConfirm} className="space-y-4">
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor="two-factor-confirm-password">{t("settings.twoFactorPassword")}</FieldLabel>
                <Input
                  id="two-factor-confirm-password"
                  type="password"
                  autoComplete="current-password"
                  value={confirmPassword}
                  onChange={(event) => setConfirmPassword(event.target.value)}
                  placeholder={t("settings.twoFactorPasswordPlaceholder")}
                  autoFocus
                  required
                />
              </Field>
              <Field>
                <FieldLabel htmlFor="two-factor-confirm-code">{t("settings.twoFactorCodeOrRecovery")}</FieldLabel>
                <Input
                  id="two-factor-confirm-code"
                  value={confirmCode}
                  onChange={(event) => setConfirmCode(event.target.value)}
                  placeholder={t("settings.twoFactorCodePlaceholder")}
                  autoComplete="one-time-code"
                  required
                />
              </Field>
              {actionError ? (
                <p role="alert" className="text-destructive text-sm">
                  {actionError}
                </p>
              ) : null}
            </FieldGroup>
            <DialogFooter className="mx-0 mb-0">
              <Button type="button" variant="outline" onClick={closeConfirm} disabled={busy === "confirm"}>
                {t("settings.twoFactorCancel")}
              </Button>
              <Button
                type="submit"
                variant={confirmAction === "disable" ? "destructive" : "default"}
                disabled={busy === "confirm" || !confirmPassword || !confirmCode.trim()}
              >
                {busy === "confirm" ? t("settings.twoFactorWorking") : t("settings.twoFactorConfirm")}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </Card>
  );
}
