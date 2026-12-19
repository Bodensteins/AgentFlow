package oci

import (
	"fmt"
	"syscall"
)

func applySeccomp(linux map[string]any, denied []string) error {
	if len(denied) == 0 {
		return nil
	}

	if _, exists := linux["seccomp"]; exists {
		return fmt.Errorf("OCI配置已包含Seccomp策略")
	}

	linux["seccomp"] = map[string]any{
		"defaultAction": "SCMP_ACT_ALLOW",

		"syscalls": []map[string]any{
			{
				"names":    denied,
				"action":   "SCMP_ACT_ERRNO",
				"errnoRet": int(syscall.EPERM),
			},
		},
	}

	return nil
}
