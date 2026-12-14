package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/k1LoW/errors"
)

// cgroup設定
type CgroupConfig struct {
	// CPU使用率の上限 (パーセント)
	MaxCpuPercent int `json:"max_cpu_percent"`
	// メモリ使用量の上限 (バイト)
	MaxMemory int `json:"max_memory"`
}

const CgroupRoot = "/sys/fs/cgroup"

func SetupCgroup(name string, pid int, c CgroupConfig) error {
	if err := os.WriteFile(filepath.Join(CgroupRoot, "cgroup.subtree_control"), []byte("+cpu +memory"), 0o700); err != nil {
		return errors.WithStack(err)
	}
	if err := os.RemoveAll(filepath.Join(CgroupRoot, name)); err != nil {
		return errors.WithStack(err)
	}
	if err := os.MkdirAll(filepath.Join(CgroupRoot, name), 0o755); err != nil {
		return errors.WithStack(err)
	}
	if err := os.WriteFile(filepath.Join(CgroupRoot, name, "cgroup.procs"), []byte(strconv.Itoa(pid)), 0o755); err != nil {
		return errors.WithStack(err)
	}
	period := 100000
	quota := c.MaxCpuPercent * period / 100
	payload := fmt.Sprintf("%d %d", quota, period)
	if err := os.WriteFile(filepath.Join(CgroupRoot, name, "cpu.max"), []byte(payload), 0o700); err != nil {
		return errors.WithStack(err)
	}
	payload = strconv.Itoa(c.MaxMemory)
	if err := os.WriteFile(filepath.Join(CgroupRoot, name, "memory.max"), []byte(payload), 0o700); err != nil {
		return errors.WithStack(err)
	}
	if err := os.WriteFile(filepath.Join(CgroupRoot, name, "memory.swap.max"), []byte("0"), 0o700); err != nil {
		return errors.WithStack(err)
	}
	return nil
}
