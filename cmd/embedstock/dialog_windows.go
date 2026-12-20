package main

import (
	"fmt"

	"golang.org/x/sys/windows"
)

func messageBox(message string, style uint32) (int32, error) {
	text, err := windows.UTF16PtrFromString(message)
	if err != nil {
		return 0, err
	}
	title, _ := windows.UTF16PtrFromString("EmbedStock")
	return windows.MessageBox(0, text, title, style|windows.MB_SETFOREGROUND)
}

func askMigration(source, dest string) (bool, error) {
	message := fmt.Sprintf("检测到旧版库存。请先关闭旧版程序。\n\n是否复制旧库存并用新版打开？\n\n原文件（保留不变）\n%s\n\n新文件（今后使用）\n%s\n\n两份库存不会同步。选择“否”将退出，不创建空库。", source, dest)
	choice, err := messageBox(message, windows.MB_YESNO|windows.MB_ICONQUESTION|windows.MB_DEFBUTTON2)
	const idYes = 6
	return choice == idYes, err
}

func showStartupError(err error) {
	messageBox("启动失败\n\n"+err.Error(), windows.MB_OK|windows.MB_ICONERROR)
}
