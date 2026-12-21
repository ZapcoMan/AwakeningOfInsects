"use client";

import { type ReactNode, useCallback, useEffect, useState } from "react";

import { format } from "date-fns";
import { RefreshCwIcon, ScrollTextIcon } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { localizedError } from "@/i18n/errors";
import { useDateLocale } from "@/i18n/use-date-locale";
import { useLiveTranslation } from "@/i18n/use-live-translation";
import { type AuthAuditItem, api } from "@/lib/api";

// AuthAuditCard 展示最近的登录、两步验证与密码操作审计记录。
export function AuthAuditCard() {
  const { t } = useLiveTranslation();
  const { dateLocale } = useDateLocale();
  const [items, setItems] = useState<AuthAuditItem[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<unknown>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await api.authAudit(50);
      setItems(Array.isArray(result?.items) ? result.items : []);
    } catch (err) {
      setError(err);
    } finally {
      setLoading(false);
      setLoaded(true);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const eventLabel = (event: string) => t(`settings.authAuditEvents.${event}`, { defaultValue: event });
  const detailLabel = (detail: string) =>
    detail ? t(`settings.authAuditDetails.${detail}`, { defaultValue: detail }) : "";

  let content: ReactNode;
  if (loading && !loaded) {
    content = <p className="text-muted-foreground text-sm">{t("common.loading")}</p>;
  } else if (error) {
    content = (
      <p role="alert" className="text-destructive text-sm">
        {t("settings.authAuditLoadFailed")}: {localizedError(error, t)}
      </p>
    );
  } else if (items.length === 0) {
    content = <p className="text-muted-foreground text-sm">{t("settings.authAuditEmpty")}</p>;
  } else {
    content = (
      <div className="overflow-x-auto rounded-lg border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t("settings.authAuditTime")}</TableHead>
              <TableHead>{t("settings.authAuditEvent")}</TableHead>
              <TableHead>{t("settings.authAuditResult")}</TableHead>
              <TableHead>{t("settings.authAuditSource")}</TableHead>
              <TableHead>{t("settings.authAuditDetail")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {items.map((item) => (
              <TableRow key={item.id}>
                <TableCell className="whitespace-nowrap text-xs">
                  {format(new Date(item.created_at), "yyyy-MM-dd HH:mm:ss", { locale: dateLocale })}
                </TableCell>
                <TableCell className="whitespace-nowrap text-xs">{eventLabel(item.event)}</TableCell>
                <TableCell>
                  <Badge variant={item.success ? "default" : "destructive"} className="text-[10px]">
                    {item.success ? t("settings.authAuditSuccess") : t("settings.authAuditFailure")}
                  </Badge>
                </TableCell>
                <TableCell className="whitespace-nowrap font-mono text-xs">{item.remote_ip || "-"}</TableCell>
                <TableCell className="text-xs">{detailLabel(item.detail) || "-"}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    );
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex items-start justify-between gap-3">
          <div className="space-y-1">
            <CardTitle className="flex items-center gap-2">
              <ScrollTextIcon className="size-4" />
              {t("settings.authAuditTitle")}
            </CardTitle>
            <CardDescription>{t("settings.authAuditHelp")}</CardDescription>
          </div>
          <Button type="button" variant="outline" size="sm" onClick={() => void load()} disabled={loading}>
            <RefreshCwIcon data-icon="inline-start" />
            {t("settings.authAuditRefresh")}
          </Button>
        </div>
      </CardHeader>
      <CardContent>{content}</CardContent>
    </Card>
  );
}
