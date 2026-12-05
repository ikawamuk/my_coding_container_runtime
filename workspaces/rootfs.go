package main

import (
	"os"

	"github.com/k1LoW/errors"
	"golang.org/x/sys/unix"
)

// rootfs設定
type RootfsConfig struct {
	// 新しい (見かけ上の) ルートディレクトリのパス
	RootDirPath string `json:"rootfs_path"`
}

func SetupRootfs(c RootfsConfig) error {
	// TODO: rootfs関連処理の実装
	if err := unix.Chroot(c.RootDirPath); err != nil {
		return errors.WithStack(err)
	}
	if err := os.Chdir("/"); err != nil {
		return errors.WithStack(err)
	}
	return nil
}
