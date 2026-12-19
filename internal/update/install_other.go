//go:build !windows

package update

import "errors"

func LaunchInstaller(InstallOptions) error {
	return errors.New("当前平台暂不支持自动安装更新")
}
