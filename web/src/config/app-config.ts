import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "惊蛰",
  version: packageJson.version,
  copyright: `© ${currentYear}, 惊蛰 (Jingzhe).`,
  meta: {
    title: "惊蛰 Jingzhe — 自主渗透测试控制台",
    description: "惊蛰无声，于无声处听惊雷 —— LLM 驱动的自主渗透测试系统控制台",
  },
};
