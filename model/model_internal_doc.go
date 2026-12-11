package model

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/uter-ai/uter/common"
)

// 内部文档目录是模型文本的确定性来源：它随仓库发布、可逐字追溯，优先级
// 高于 LLM 生成。目录可用 MODEL_DIMENSION_DOC_DIR 覆盖，便于测试桩与私有部署。
const defaultModelDocDir = "web/src/docs-content/api/zh"

// internalDocGenericTokens 在按模型名匹配文档时不携带区分度，跳过它们可以
// 避免 seedance-2.5 命中任意 "video-generation" 文档这种假匹配。
var internalDocGenericTokens = map[string]bool{
	"model": true, "models": true, "api": true, "chat": true,
	"video": true, "image": true, "audio": true, "text": true,
	"generation": true, "generations": true, "openai": true,
}

var (
	internalDocTokenPattern = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9]*`)
	internalDocLinkPattern  = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	internalDocCodePattern  = regexp.MustCompile("`([^`]+)`")
	internalDocBoldPattern  = regexp.MustCompile(`\*\*([^*]+)\*\*`)
)

// InternalModelDocDescription 从站内文档目录为一个模型找到最贴近的说明文本，
// 并返回可审计的相对路径。找不到时返回空串，由上层继续走官网或 LLM。
//
// 匹配只要求「模型名里至少有一个有区分度的词出现在文件名里」，取命中词
// 最多、路径字典序最小的一篇。它只补描述文本，不解析任何价格数字。
func InternalModelDocDescription(modelName string) (string, string) {
	dir := strings.TrimSpace(common.GetEnvOrDefaultString("MODEL_DIMENSION_DOC_DIR", defaultModelDocDir))
	dirs := []string{}
	if dir != "" {
		dirs = append(dirs, dir)
	}
	// 生产进程的工作目录不一定是仓库根，补一条相对源码位置的兜底路径。
	if _, source, _, ok := runtime.Caller(0); ok {
		dirs = append(dirs, filepath.Join(filepath.Dir(source), "..", defaultModelDocDir))
	}
	tokens := internalDocMatchTokens(modelName)
	if len(tokens) == 0 {
		return "", ""
	}
	// 按目录优先级返回；环境变量指定的目录一旦命中，就不能被源码兜底目录
	// 里同名文档覆盖，否则测试桩与私有目录无法真正生效。
	for _, directory := range dirs {
		bestPath := ""
		bestScore := 0
		entries, err := os.ReadDir(directory)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := strings.ToLower(entry.Name())
			if !strings.HasSuffix(name, ".mdx") && !strings.HasSuffix(name, ".md") {
				continue
			}
			// 文档名按与模型名相同的规则切成 token 后做**整词相等**比较，
			// 而不是子串包含。子串匹配会让 seedance-2.0-mini 的 "mini"
			// 命中 ai-model-audio-gemini.mdx 里的 "gemini"，把视频模型
			// 错配成 Gemini 音频接口的说明（真实线上 bug）。文档名形如
			// ai-model-videos-seedance.mdx，token 以 "-" / "." 分隔，
			// 整词相等既能命中 seedance，又不会误伤别名子串。
			fileTokens := internalDocMatchTokens(name)
			fileTokenSet := make(map[string]struct{}, len(fileTokens))
			for _, token := range fileTokens {
				fileTokenSet[token] = struct{}{}
			}
			score := 0
			for _, token := range tokens {
				if _, ok := fileTokenSet[token]; ok {
					score++
				}
			}
			if score == 0 {
				continue
			}
			path := filepath.Join(directory, entry.Name())
			if score > bestScore || (score == bestScore && path < bestPath) {
				bestPath, bestScore = path, score
			}
		}
		if bestPath == "" {
			continue
		}
		raw, err := os.ReadFile(bestPath)
		if err != nil {
			continue
		}
		if description := extractInternalDocDescription(string(raw)); description != "" {
			return description, filepath.ToSlash(bestPath)
		}
	}
	return "", ""
}

func internalDocMatchTokens(modelName string) []string {
	seen := make(map[string]struct{})
	tokens := make([]string, 0)
	for _, raw := range internalDocTokenPattern.FindAllString(strings.ToLower(modelName), -1) {
		if len(raw) < 3 || internalDocGenericTokens[raw] {
			continue
		}
		if _, ok := seen[raw]; ok {
			continue
		}
		seen[raw] = struct{}{}
		tokens = append(tokens, raw)
	}
	return tokens
}

// extractInternalDocDescription 取正文第一段有效说明：跳过标题、表格、代码
// 围栏、列表与front matter，只返回第一段自然语言文本。
func extractInternalDocDescription(raw string) string {
	inFrontMatter := false
	inCodeBlock := false
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "---" {
			inFrontMatter = !inFrontMatter
			continue
		}
		if inFrontMatter {
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock || trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "|") ||
			strings.HasPrefix(trimmed, ">") || strings.HasPrefix(trimmed, "-") ||
			strings.HasPrefix(trimmed, "*") || strings.HasPrefix(trimmed, "<!--") {
			continue
		}
		text := internalDocLinkPattern.ReplaceAllString(trimmed, "$1")
		text = internalDocCodePattern.ReplaceAllString(text, "$1")
		text = internalDocBoldPattern.ReplaceAllString(text, "$1")
		text = strings.TrimSpace(text)
		if text != "" {
			return text
		}
	}
	return ""
}
