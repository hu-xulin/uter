import path from 'node:path';

const FORBIDDEN_RULES = [
  {
    id: 'UTER-FORBIDDEN-ENV',
    category: 'B',
    reason: '真实环境文件不得进入 Git',
    test: (p) => /(^|\/)\.env(?:\..+)?$/i.test(p) && !/(^|\/)\.env\.(?:example|sample|template)$/i.test(p),
  },
  {
    id: 'UTER-FORBIDDEN-PRIVATE-KEY',
    category: 'B',
    reason: '私钥或密钥容器不得进入 Git',
    test: (p) => /\.(?:key|p12|pfx|jks|keystore)$/i.test(p) || /(^|\/)(?:id_rsa|id_ed25519)$/i.test(p),
  },
  {
    id: 'UTER-FORBIDDEN-DATABASE',
    category: 'B',
    reason: '数据库文件、快照或转储不得进入 Git',
    test: (p) => /\.(?:db|sqlite|sqlite3|db-wal|db-shm|sqlite-wal|sqlite-shm|db-journal|dump|bak|backup)(?:\..*)?$/i.test(p),
  },
  {
    id: 'UTER-FORBIDDEN-LOG',
    category: 'B',
    reason: '运行日志不得进入 Git',
    test: (p) => /\.log(?:\..*)?$/i.test(p) || /(^|\/)logs?\//i.test(p),
  },
  {
    id: 'UTER-FORBIDDEN-BUILD-ARTIFACT',
    category: 'B',
    reason: '依赖、构建产物或测试报告不得进入 Git',
    test: (p) => /(^|\/)(?:node_modules|dist|build|coverage|test-results|playwright-report|blob-report|\.cache|tsgo-cache)\//i.test(p),
  },
  {
    id: 'UTER-FORBIDDEN-AI-LOCAL-STATE',
    category: 'B',
    reason: 'AI Agent 本机私有状态不得进入 Git',
    test: (p) => /(^|\/)(?:\.workbuddy-ai|\.workbuddy|\.claude|\.cursor|\.plans|\.review|_reports|\.db-rescue)(?:\/|$)/i.test(p),
  },
  {
    id: 'UTER-FORBIDDEN-CREDENTIAL-FILE',
    category: 'B',
    reason: '凭据文件不得进入 Git',
    test: (p) => /(^|\/)(?:credentials\.json|service-account\.json)$/i.test(p) || /(^|\/)secrets?\//i.test(p),
  },
];

const CONDITIONAL_RULES = [
  {
    id: 'UTER-CONDITIONAL-TEMPLATE',
    reason: '模板必须逐文件确认仅含占位符',
    test: (p) => /(^|\/)\.env\.(?:example|sample|template)$/i.test(p),
  },
  {
    id: 'UTER-CONDITIONAL-DATA',
    reason: '数据文件必须证明为合成或公开数据',
    test: (p) => /\.(?:ya?ml|toml|sql|csv|json|har)$/i.test(p),
  },
  {
    id: 'UTER-CONDITIONAL-MEDIA',
    reason: '媒体文件必须确认是正式资产且无隐私',
    test: (p) => /\.(?:png|jpe?g|gif|webp|pdf|mp4|mov|zip|tar|tgz|gz)$/i.test(p),
  },
  {
    id: 'UTER-CONDITIONAL-REPORT',
    reason: '审计证据必须确认不含敏感原文',
    test: (p) => /(^|\/)reports?\//i.test(p) || /\.(?:md|txt)$/i.test(p),
  },
];

const FORMAL_RULES = [
  {
    id: 'UTER-FORMAL-ASSET',
    reason: '正式源代码、配置、测试或规范资产',
    test: (p) => /\.(?:go|mod|sum|ts|tsx|js|mjs|cjs|jsx|css|scss|html|mdx|proto|graphql|sh|py)$/i.test(p)
      || /(^|\/)(?:\.github|docs|scripts|tests?|\.uap)\//i.test(p)
      || /(?:^|\/)(?:Dockerfile|Makefile|bun\.lock|LICENSE|NOTICE|go\.mod|go\.sum)$/i.test(p),
  },
];

// 精确放行的正式资产：这些路径已被审计确认为源码级测试夹具或正式协作规范，
// 并非构建产物/本机状态。仅按确切路径放行，不放宽任何敏感信息检测规则。
const FORMAL_ALLOWLIST = [
  {
    id: 'UTER-FORMAL-TEST-FIXTURE-DIST',
    reason: 'router/web/dist 下的最小 HTML 是已跟踪的正式测试夹具，不是构建产物',
    test: (p) => p === 'router/web/dist/index.html'
      || p === 'router/web/dist/docs-content/index.html',
  },
  {
    id: 'UTER-FORMAL-CLAUDE-SKILL',
    reason: '.claude/skills 下的 SKILL.md 是已跟踪的正式协作资产，不是本机私有状态',
    test: (p) => /^\.claude\/skills\/[^/]+\/SKILL\.md$/i.test(p),
  },
  {
    id: 'UTER-FORMAL-EXTENSIONLESS',
    reason: '项目已知的无扩展名正式资产（ignore 规则、Git hooks）',
    test: (p) => [
      '.gitignore', '.dockerignore',
      '.githooks/pre-commit', '.githooks/commit-msg', '.githooks/pre-push',
      '.githooks/reference-transaction',
    ].includes(p) || /(^|\/)web\/\.gitignore$/i.test(p),
  },
];

export function classifyFile(filePath) {
  const normalized = String(filePath ?? '').replaceAll('\\', '/');
  const ext = path.extname(normalized).toLowerCase();

  for (const rule of FORMAL_ALLOWLIST) {
    if (rule.test(normalized)) {
      return {
        category: 'A',
        rule_id: rule.id,
        formal_asset: true,
        sensitive_possible: false,
        reason: rule.reason,
      };
    }
  }

  for (const rule of FORBIDDEN_RULES) {
    if (rule.test(normalized)) {
      return {
        category: 'B',
        rule_id: rule.id,
        formal_asset: false,
        sensitive_possible: true,
        reason: rule.reason,
      };
    }
  }

  for (const rule of CONDITIONAL_RULES) {
    if (rule.test(normalized)) {
      return {
        category: 'C',
        rule_id: rule.id,
        formal_asset: true,
        sensitive_possible: true,
        reason: rule.reason,
      };
    }
  }

  for (const rule of FORMAL_RULES) {
    if (rule.test(normalized)) {
      return {
        category: 'A',
        rule_id: rule.id,
        formal_asset: true,
        sensitive_possible: false,
        reason: rule.reason,
      };
    }
  }

  return {
    category: 'E',
    rule_id: 'UTER-UNCLASSIFIED',
    formal_asset: false,
    sensitive_possible: true,
    reason: `无法自动判定文件类型（ext=${ext || 'none'}），需人工确认`,
  };
}
