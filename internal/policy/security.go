package policy

import "slices"

// DefaultSecurity 返回AgentFlow默认安全策略
func DefaultSecurity() Security {
	return Security{
		DenySyscalls: []string{
			"mount",
			"umount2",
			"pivot_root",
			"ptrace",
			"bpf",
		},

		MaskedPaths: []string{
			"/proc/kcore",
			"/proc/keys",
			"/sys/firmware",
		},

		ReadonlyPaths: []string{
			"/proc/sys",
			"/proc/sysrq-trigger",
		},
	}
}

// Effective 合并默认安全策略和用户追加策略
func (s Security) Effective() Security {
	defaults := DefaultSecurity()

	return Security{
		DenySyscalls: mergeUnique(
			defaults.DenySyscalls,
			s.DenySyscalls,
		),

		MaskedPaths: mergeUnique(
			defaults.MaskedPaths,
			s.MaskedPaths,
		),

		ReadonlyPaths: mergeUnique(
			defaults.ReadonlyPaths,
			s.ReadonlyPaths,
		),
	}
}

// mergeUnique 合并字符串切片并去重
func mergeUnique(base, extra []string) []string {
	result := slices.Clone(base)

	for _, item := range extra {
		if !slices.Contains(result, item) {
			result = append(result, item)
		}
	}

	return result
}
