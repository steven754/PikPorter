package app

import (
	"errors"
	"fmt"
	"os"
)

const (
	qualityAuto     = "auto"
	qualityPrefer   = "prefer"
	qualityOriginal = "original"
	// 经验阈值，只用于自动模式和解析页提示。最终以文件接口返回为准。
	originCap = 1800 << 20
)

var (
	errNoOriginal = errors.New("该视频没有可用的原画直链，已保留断点。可选择原画优先后重新提交")
	errNoDirect   = errors.New("该文件无免账号直链（非视频需配账号转存兜底）")
)

func videoQuality(value string) (string, error) {
	switch value {
	case "", qualityAuto:
		return qualityAuto, nil
	case qualityPrefer, qualityOriginal:
		return value, nil
	default:
		return "", fmt.Errorf("不支持的画质策略，请重新选择")
	}
}

func (t *Task) policy() string {
	if t.Quality == "" {
		return qualityAuto
	}
	return t.Quality
}

// 只在已经核实来源的相同文件之间比较。原画可以满足不同策略，
// 正在进行的任务则必须保持各自的策略，以免重试时静默降低画质。
func (t *Task) accepts(other *Task) bool {
	if other.Status == "completed" {
		if !other.Transcoded {
			return true
		}
		return t.policy() == qualityAuto || (t.policy() == qualityPrefer && other.policy() == qualityPrefer)
	}
	return t.policy() == other.policy()
}

func (t *Task) hasCheckpoint() bool {
	target, ok := taskTargetPath(t.SaveDir, t.Path)
	if !ok {
		return false
	}
	fi, err := os.Lstat(t.partPath(target))
	return err == nil && fi.Mode().IsRegular() && fi.Size() > 0
}

// 已选定的版本在续传和换链时优先。若原画受限，仍允许按策略退回转码版。
func (t *Task) linkPreference(fallback bool) (string, bool) {
	policy := t.policy()
	if !t.Resolved || t.Quality == "" || policy == qualityOriginal {
		return policy, fallback
	}
	return qualityPrefer, fallback || t.Transcoded
}

// 分享直链和账号转存使用同一选择逻辑。换链仍需遵守任务创建时的策略。
func (f shareFile) mediaLink(policy string, size int64, fallback bool) (string, bool, error) {
	var original, trans string
	for _, m := range f.Medias {
		if m.Link.URL == "" {
			continue
		}
		if m.IsOrigin && original == "" {
			original = m.Link.URL
		} else if !m.IsOrigin && trans == "" {
			trans = m.Link.URL
		}
	}
	if original == "" {
		original = f.WebContentLink
	}
	if f.sizeInt() > 0 {
		size = f.sizeInt()
	}
	if policy == qualityOriginal {
		if original == "" {
			return "", false, errNoOriginal
		}
		return original, false, nil
	}
	if trans != "" && (fallback || original == "" || (policy == qualityAuto && (size > originCap || size == 0))) {
		return trans, true, nil
	}
	if original != "" {
		return original, false, nil
	}
	return "", false, errNoDirect
}
