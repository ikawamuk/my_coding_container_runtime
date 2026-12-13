package main

import (
	"os"
	"path/filepath"

	"github.com/k1LoW/errors"
	"golang.org/x/sys/unix"
)

// rootfs設定
type RootfsConfig struct {
	// 新しい (見かけ上の) ルートディレクトリのパス
	RootDirPath string `json:"rootfs_path"`
}

type Mount struct {
	Target string `json:"path"`
	FsType string `json:"fs_type"`
}

var mounts = []Mount{
	{Target: "proc", FsType: "proc"},
	{Target: "dev", FsType: "tmpfs"},
	{Target: "tmp", FsType: "tmpfs"},
}

func SetupRootfs(c RootfsConfig) error {
	// TODO: rootfs関連処理の実装
	if err := unix.Mount("", "/", "", unix.MS_REC|unix.MS_SLAVE, ""); err != nil {
		return errors.WithStack(err)
	}
	if err := os.MkdirAll(filepath.Join(c.RootDirPath, "/.old_root"), 0o755); err != nil {
		return errors.WithStack(err)
	}
	if err := unix.Mount(c.RootDirPath, c.RootDirPath, "", unix.MS_BIND, ""); err != nil {
		return errors.WithStack(err)
	}

	for _, mount := range mounts {
		if err := os.MkdirAll(filepath.Join(c.RootDirPath, mount.Target), 0o755); err != nil {
			return errors.WithStack(err)
		}
		if err := unix.Mount("", filepath.Join(c.RootDirPath, mount.Target), mount.FsType, 0, ""); err != nil {
			return errors.WithStack(err)
		}
	}

	if err := unix.PivotRoot(c.RootDirPath, filepath.Join(c.RootDirPath, "/.old_root")); err != nil {
		return errors.WithStack(err)
	}
	if err := unix.Unmount("/.old_root", unix.MNT_DETACH); err != nil {
		return errors.WithStack(err)
	}
	if err := os.Remove("/.old_root"); err != nil {
		return errors.WithStack(err)
	}
	if err := os.Chdir("/"); err != nil {
		return errors.WithStack(err)
	}

	return nil
}
