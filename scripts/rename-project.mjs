#!/usr/bin/env node
// rename-project.mjs — 将本项目（基于 RuoJi6/ARTEX 二次开发的衍生作品）整体更名为新项目名。
//
// 为什么单独做成脚本：项目名散落在 Go 模块路径、环境变量前缀、Docker 镜像/容器名、
// Cookie、Docker label、界面文案、脚本与文档里，靠手改一定会漏。此脚本统一处理，
// 并默认 dry-run，确认无误后再加 --apply。
//
// 用法（在仓库根目录）：
//   node scripts/rename-project.mjs --name NovaScan --module github.com/acme/novascan
//   node scripts/rename-project.mjs --name NovaScan --module github.com/acme/novascan --apply
//
// 可选参数：
//   --slug <slug>            二进制/镜像/包名用的短名，默认取 --name 小写去符号
//   --env <PREFIX>           环境变量/常量前缀，默认 slug 大写，如 NOVASCAN
//   --repo <owner>/<repo>    GitHub 仓库（自更新检查用），默认从 github.com 模块路径推导
//   --docker-repo <ns>/<img> Docker Hub 镜像名，默认 <repo owner 小写>/<slug>
//   --root <dir>             项目根目录，默认当前目录
//
// 规则：
//   - 保留上游归属链接/声明：含「二次开发 / based on / derived / forked / upstream」等
//     上下文的行不替换；NOTICE.md、LICENSE、本脚本自身也不替换。
//   - 替换后上游引用仍可追溯；更名不会删除 AGPL-3.0 归属义务。
//   - 不触碰 .git / node_modules / .next / .idea / screenshots 等目录与二进制文件。

import fs from "node:fs";
import path from "node:path";
import process from "node:process";

const SKIP_DIRS = new Set([
  ".git",
  "node_modules",
  ".next",
  ".idea",
  ".workbuddy",
  ".vercel",
  ".turbo",
  "dist",
  "data",
  "screenshots",
]);
const SKIP_FILES = new Set(["NOTICE.md", "LICENSE", "scripts/rename-project.mjs"]);
const EXT_ALLOW = new Set([
  ".go",
  ".ts",
  ".tsx",
  ".js",
  ".jsx",
  ".mjs",
  ".cjs",
  ".json",
  ".md",
  ".yml",
  ".yaml",
  ".sh",
  ".bash",
  ".bat",
  ".cmd",
  ".ps1",
  ".sql",
  ".toml",
  ".html",
  ".css",
  ".scss",
  ".txt",
  ".example",
  ".conf",
  ".ini",
  ".env",
  ".py",
  ".webmanifest",
]);
const NAME_ALLOW = new Set([
  "Dockerfile",
  "Dockerfile.gateway",
  "Dockerfile.sandbox",
  "Dockerfile.bench",
  ".env.example",
  ".gitignore",
  ".dockerignore",
  ".gitattributes",
  "go.mod",
]);

// 归属声明所在的行保持原样，避免把上游链接改成自己的仓库。
// 只匹配具体声明句，避免误伤含「上游 / derived / based on」的普通代码注释。
const ATTRIBUTION_LINE =
  /二次开发声明|Derived-work notice|本项目是基于|This project is a secondary development|二次开发；上游|based on \[RuoJi6\/ARTEX\]|based on \[https:\/\/github\.com\/RuoJi6\/ARTEX|upstream originated|上游 `RuoJi6\/ARTEX`|上游源自|forked from \[Autumn-27\/ARTEX\]|maintained by \[ChainReactors\]|原由 \[ChainReactors\]|本仓库移除了上游/;

function usage(code = 0) {
  const text = fs.readFileSync(new URL(import.meta.url), "utf8");
  const body = text.slice(text.indexOf("// 用法"), text.indexOf("import fs"));
  console.log(body.replace(/^\/\/ ?/gm, "").trim());
  process.exit(code);
}

function parseArgs(argv) {
  const out = { apply: false };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--help" || a === "-h") usage(0);
    if (a === "--apply") {
      out.apply = true;
      continue;
    }
    if (!a.startsWith("--")) throw new Error(`未知参数: ${a}`);
    const key = a.slice(2);
    const val = argv[++i];
    if (val === undefined || val.startsWith("--")) throw new Error(`参数 ${a} 缺少值`);
    out[key] = val;
  }
  return out;
}

function validate(opts) {
  const name = String(opts.name || "").trim();
  if (!/^[A-Za-z][A-Za-z0-9-]*$/.test(name)) {
    throw new Error("--name 必须是字母开头的单段品牌名（字母/数字/连字符），例如 NovaScan");
  }
  const slug = String(opts.slug || name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "")).trim();
  if (!/^[a-z][a-z0-9-]*$/.test(slug)) {
    throw new Error("--slug 必须是小写字母开头，仅含小写字母/数字/连字符");
  }
  const env = String(opts.env || slug.toUpperCase().replace(/[^A-Z0-9]+/g, "_")).trim();
  if (!/^[A-Z][A-Z0-9_]*$/.test(env)) {
    throw new Error("--env 必须是大写字母开头，仅含大写字母/数字/下划线");
  }
  const mod = String(opts.module || "").trim();
  if (!/^[A-Za-z0-9.-]+\.[A-Za-z]{2,}\/[A-Za-z0-9_.-]+(\/[A-Za-z0-9_.-]+)*$/.test(mod)) {
    throw new Error("--module 必须是合法 Go 模块路径，例如 github.com/your-name/your-repo");
  }
  let repo = String(opts.repo || "").trim();
  if (!repo) {
    const parts = mod.split("/");
    if (parts[0].toLowerCase() === "github.com" && parts.length >= 3) {
      repo = `${parts[1]}/${parts[2]}`;
    } else {
      throw new Error("无法从 --module 推导 GitHub 仓库，请显式传 --repo owner/repo");
    }
  }
  if (!/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(repo)) {
    throw new Error("--repo 格式应为 owner/repo");
  }
  const dockerRepo = String(
    opts["docker-repo"] || `${repo.split("/")[0].toLowerCase()}/${slug}`,
  ).trim();
  if (!/^[a-z0-9][a-z0-9_.-]*\/[a-z0-9][a-z0-9_.-]*$/.test(dockerRepo)) {
    throw new Error("--docker-repo 格式应为小写 Docker Hub 用户名/镜像名，例如 acme/novascan");
  }
  for (const [k, v] of Object.entries({ name, slug, env, module: mod, repo, dockerRepo })) {
    if (/artex/i.test(v)) throw new Error(`--${k} 不能包含旧的 ARTEX 名称: ${v}`);
  }
  return {
    apply: !!opts.apply,
    root: path.resolve(String(opts.root || process.cwd())),
    name,
    slug,
    env,
    module: mod,
    repo,
    dockerRepo,
  };
}

const UPSTREAM_MARK = "\u0000UPSTREAM_AUTUMN27_ARTEX\u0000";

// 单行替换。顺序很重要：先处理带后缀/路径的形态，再处理裸词。
function rewriteLine(line, c, stats) {
  if (ATTRIBUTION_LINE.test(line)) {
    stats.attributionLines++;
    return line;
  }
  let out = line.replace(/Autumn-27\/ARTEX/g, UPSTREAM_MARK);
  const rules = [
    ["RuoJi6/ARTEX", c.repo],
    ["github.com/Autumn-27/artex", c.module],
    ["ruoji6/artex", c.dockerRepo],
    ["ARTEX_", `${c.env}_`],
    ["artex_", `${c.slug}_`],
    ["ARTEX", c.name],
    ["Artex", c.name],
    ["artex", c.slug],
  ];
  for (const [from, to] of rules) {
    if (out.includes(from)) {
      const n = out.split(from).length - 1;
      out = out.split(from).join(to);
      stats.rules[from] = (stats.rules[from] || 0) + n;
    }
  }
  return out.replaceAll(UPSTREAM_MARK, "Autumn-27/ARTEX");
}

function allowedFile(rel, base) {
  if (SKIP_FILES.has(rel)) return false;
  if (NAME_ALLOW.has(base)) return true;
  if (base.startsWith("Dockerfile")) return true;
  return EXT_ALLOW.has(path.extname(base).toLowerCase());
}

function walk(root) {
  const files = [];
  const dirs = [];
  (function rec(dir) {
    for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
      if (ent.isDirectory()) {
        if (SKIP_DIRS.has(ent.name)) continue;
        const abs = path.join(dir, ent.name);
        dirs.push(abs);
        rec(abs);
      } else if (ent.isFile()) {
        files.push(path.join(dir, ent.name));
      }
    }
  })(root);
  return { files, dirs };
}

function main() {
  const c = validate(parseArgs(process.argv.slice(2)));
  if (!fs.existsSync(path.join(c.root, "go.mod"))) {
    throw new Error(`--root 下找不到 go.mod: ${c.root}`);
  }
  const { files, dirs } = walk(c.root);
  const stats = { attributionLines: 0, rules: {} };
  const changed = [];
  const planned = [];

  for (const abs of files) {
    const rel = path.relative(c.root, abs).split(path.sep).join("/");
    if (!allowedFile(rel, path.basename(abs))) continue;
    const st = fs.statSync(abs);
    if (st.size > 4 * 1024 * 1024) continue; // 4MB 以上视为数据/二进制，跳过
    const raw = fs.readFileSync(abs, "utf8");
    if (raw.includes("\u0000")) continue; // 二进制
    let touched = false;
    const next = raw
      .split("\n")
      .map((line) => {
        const r = rewriteLine(line, c, stats);
        if (r !== line) touched = true;
        return r;
      })
      .join("\n");
    if (touched) {
      changed.push(rel);
      if (c.apply) fs.writeFileSync(abs, next, "utf8");
    }
  }

  // 文件名/目录名里含旧短名的也要改。
  const brandPath = (s) =>
    s.replace(/ARTEX/g, c.name).replace(/Artex/g, c.name).replace(/artex/g, c.slug);
  const pathRenames = [];
  const cmp = (a, b) => b.split(path.sep).length - a.split(path.sep).length;
  for (const abs of [...dirs].sort(cmp).concat(files)) {
    const base = path.basename(abs);
    if (!/artex/i.test(base)) continue;
    const rel = path.relative(c.root, abs).split(path.sep).join("/");
    if (SKIP_DIRS.has(path.basename(path.dirname(abs))) || rel.startsWith(".idea/")) continue;
    const target = path.join(path.dirname(abs), brandPath(base));
    pathRenames.push([rel, path.relative(c.root, target).split(path.sep).join("/")]);
    if (c.apply) fs.renameSync(abs, target);
  }

  const summary = {
    mode: c.apply ? "APPLIED" : "DRY-RUN（未修改任何文件，确认后加 --apply）",
    target: {
      name: c.name,
      slug: c.slug,
      env: c.env,
      module: c.module,
      repo: c.repo,
      dockerRepo: c.dockerRepo,
    },
    filesToChange: changed.length,
    pathRenames,
    ruleHits: stats.rules,
    preservedAttributionLines: stats.attributionLines,
  };
  console.log(JSON.stringify(summary, null, 2));
  if (!c.apply) {
    console.log("\n抽样改动文件（前 25 个）：");
    for (const f of changed.slice(0, 25)) console.log("  " + f);
  }
  if (c.apply) {
    console.log("\n完成。下一步请检查：");
    console.log("  1) 上游归属链接与 NOTICE.md / LICENSE 是否保留；");
    console.log("  2) go build ./... 与前端构建是否通过；");
    console.log("  3) git diff 复核后提交。");
  }
}

try {
  main();
} catch (err) {
  console.error(`错误：${err.message}`);
  process.exit(1);
}
