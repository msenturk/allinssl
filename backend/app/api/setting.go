package api

import (
	"ALLinSSL/backend/internal/setting"
	"ALLinSSL/backend/public"
	"fmt"
	"github.com/gin-gonic/gin"
	"os"
	"path/filepath"
)

func GetSetting(c *gin.Context) {
	data, err := setting.Get()
	if err != nil {
		public.FailMsg(c, err.Error())
		return
	}
	public.SuccessData(c, data, 0)
}

func SaveSetting(c *gin.Context) {
	var data setting.Setting
	if err := c.Bind(&data); err != nil {
		public.FailMsg(c, public.T(c, "param.error"))
		return
	}
	if err := setting.Save(&data); err != nil {
		public.FailMsg(c, err.Error())
		return
	}
	public.SuccessMsg(c, public.T(c, "save.success"))

}

func Shutdown(c *gin.Context) {
	setting.Shutdown()
	public.SuccessMsg(c, public.T(c, "close.success"))
}

func Restart(c *gin.Context) {
	setting.Restart()
	public.SuccessMsg(c, public.T(c, "restart.success"))
}

func GetVersion(c *gin.Context) {
	data, err := setting.GetVersion()
	if err != nil {
		public.FailMsg(c, err.Error())
		return
	}
	public.SuccessData(c, data, 0)
}

func DownloadData(c *gin.Context) {
	dbPath := "data/data.db"
	dbName := filepath.Base(dbPath)

	// 设置响应头，让浏览器下载文件
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", "attachment; filename=\""+dbName+"\"")
	c.File(dbPath)
}

func UploadData(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		public.FailMsg(c, fmt.Sprintf("%s: %s", public.T(c, "upload.failed"), err.Error()))
		return
	}
	// 检查文件类型
	if filepath.Ext(file.Filename) != ".db" {
		public.FailMsg(c, public.T(c, "file.type.error"))
		return
	}
	// 备份源文件
	// 修改源文件名为 data.db.bak
	err = os.Rename("data/data.db", "data/data.db.bak")
	if err != nil {
		public.FailMsg(c, fmt.Sprintf("%s: %s", public.T(c, "save.failed"), err.Error()))
		return
	}

	if err := c.SaveUploadedFile(file, "data/data.db"); err != nil {
		public.FailMsg(c, fmt.Sprintf("%s: %s", public.T(c, "save.failed"), err.Error()))
		return
	}

	public.SuccessMsg(c, public.T(c, "data.upload.success"))
}
