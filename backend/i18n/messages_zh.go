package i18n

// zhCN Chinese message catalog
var zhCN = map[string]string{
	// API response - success messages
	"add.success":              "添加成功",
	"update.success":           "修改成功",
	"delete.success":           "删除成功",
	"save.success":             "保存成功",
	"execute.success":          "执行成功",
	"stop.success":             "停止成功",
	"send.success":             "发送成功",
	"test.success":             "请求测试成功",
	"import.success":           "导入成功",
	"upload.success":           "上传成功",
	"close.success":            "关闭成功",
	"restart.success":          "正在重启...",
	"copy.success":             "复制成功",
	"operation.success":        "操作成功",

	// API response - validation messages
	"id.required":              "ID不能为空",
	"name.required":            "名称不能为空",
	"type.required":            "类型不能为空",
	"config.required":          "配置不能为空",
	"param.error":              "参数错误",
	"file.type.error":          "只允许上传 .db 文件",
	"upload.failed":            "文件上传失败",
	"upload.too.large":         "上传文件过大，最大限制10MB",
	"parse.failed":             "文件解析失败",
	"save.failed":              "保存文件失败",
	"import.failed":            "文件导入失败",
	"email.required":           "邮件不能为空",
	"ca.required":              "CA不能为空",
	"hmac.required":            "HmacEncoded不能为空",
	"mail.required":            "mail不能为空",
	"plugin.name.required":     "插件名称不能为空",

	// API response - error messages
	"resource.not.found":       "请求的资源不存在",
	"page.load.failed":         "页面加载失败",
	"cert.not.found":           "证书不存在",
	"ca.not.found":             "CA不存在",
	"account.not.found":        "账户不存在",
	"unsupported.provider":     "不支持的提供商",
	"unsupported.test.provider":"不支持测试的提供商",
	"unsupported.deploy":       "不支持的部署: %s",
	"unsupported.type":         "不支持的类型",
	"unsupported.method":       "暂不支持的HTTP方法",
	"unsupported.compress":     "不支持的压缩格式",

	// Login messages
	"login.success":            "登录成功",
	"logout.success":           "登出成功",
	"user.not.found":           "用户不存在",
	"password.error":           "密码错误",
	"login.too.many":           "登录次数过多，请15分钟后再试",
	"captcha.error":            "验证码错误",
	"captcha.required":         "需要验证码",

	// Monitor messages
	"monitor.add.success":      "添加成功",
	"monitor.update.success":   "修改成功",
	"monitor.delete.success":   "删除成功",
	"monitor.no.valid.data":    "文件中没有有效的监控数据",

	// Workflow messages
	"workflow.add.success":     "添加成功",
	"workflow.delete.success":  "删除成功",
	"workflow.execute.success": "执行成功",
	"workflow.stop.success":    "停止成功",

	// Access messages
	"access.test.success":      "请求测试成功！",

	// Setting messages
	"setting.save.success":     "保存成功",
	"setting.shutdown":         "关闭成功",
	"setting.restart":          "正在重启...",
	"data.upload.success":      "数据上传成功",

	// Certificate messages
	"cert.create.success":      "证书创建成功",
	"ca.root.create.success":   "根证书创建成功",
	"ca.intermediate.create.success": "中间证书创建成功",
	"ca.leaf.create.success":   "证书创建成功",

	// Notification messages
	"notification.add.success": "添加成功",
	"notification.update.success": "修改成功",
	"notification.delete.success": "删除成功",
	"notification.send.success":"发送成功",

	// Deploy error messages
	"deploy.cert.not.found":    "证书不存在",
	"deploy.param.error":       "参数错误：provider_id",
	"deploy.config.error":      "api配置错误",
	"deploy.domain.error":      "参数错误：domain",
	"deploy.cert.key.error":    "证书错误：key",
	"deploy.cert.pem.error":    "证书错误：cert",
	"deploy.test.failed":       "测试请求失败: %v",
	"deploy.create.failed":     "创建证书失败: %v",
	"deploy.update.failed":     "更新证书失败: %v",
	"deploy.fetch.instance.failed": "获取地区实例ID失败: %v",
	"deploy.fetch.domain.failed":   "获取域名配置详情失败: %v",
	"deploy.tencent.error":     "腾讯云 API 错误: %v",
	"deploy.tencent.failed":    "部署证书失败: %v",
	"deploy.tencent.empty":     "部署证书失败: 响应为空",
	"deploy.tencent.busy":      "腾讯云当前存在部署中的任务，未创建新的部署任务，部署中的任务ID为：%d",
	"deploy.ssh.parse.passkey.failed": "无法解析带密码的私钥: %v",
	"deploy.ssh.parse.key.failed": "无法解析私钥: %v",
	"deploy.ssh.no.auth":       "未提供有效的认证方式",
	"deploy.ssh.cmd.pre.failed":"执行前置命令失败: %v",
	"deploy.ssh.cmd.post.failed":"执行后置命令失败: %v",
	"deploy.ssh.remote.dir.failed": "创建远程目录失败: %v",
	"deploy.ssh.remote.file.failed": "创建远程文件失败: %v",
	"deploy.ssh.remote.write.failed": "写入远程文件失败: %v",
	"deploy.ssh.dir.failed":    "创建目录失败: %v",
	"deploy.ssh.write.failed":  "写文件失败: %v",
	"deploy.ssh.session.failed":"新建会话失败: %v",
	"deploy.ssh.connect.failed":"SSH连接失败: %v",
	"deploy.ssh.failed":        "SSH 部署失败: %v",
	"deploy.ssh.cmd.failed":    "命令执行失败: %v, %s",
	"deploy.ssh.cert.write.failed": "写入证书失败: %v",
	"deploy.ssh.key.write.failed":  "写入私钥失败: %v",
	"deploy.webhook.parse.failed":  "webhook数据解析失败",
	"deploy.webhook.failed":    "webhook请求失败",
	"deploy.webhook.status.error":  "webhook返回错误状态码",
	"deploy.webhook.unsupported.method": "暂不支持的HTTP方法",
	"deploy.webhook.header.parse.failed": "解析请求头错误",

	// Report/Notification error messages
	"report.dingtalk.failed":   "请求钉钉失败",
	"report.feishu.failed":     "请求飞书失败",
	"report.feishu.send.failed":"飞书发送失败",
	"report.not.found":         "没有找到此通知配置",
	"report.type.error":        "通知类型错误",
	"report.unsupported.type":  "不支持的通知类型",

	// Database errors
	"db.file.not.found":        "错误：指定数据库文件不存在",
	"db.table.create.failed":   "创建表 %s 失败",
	"db.table.read.failed":     "读取表 %s 数据失败",

	// Logger errors
	"logger.dir.create.failed": "创建日志目录失败",
	"logger.open.failed":       "无法打开日志文件",

	// Cert errors
	"cert.parse.failed":        "解析证书失败",
	"cert.key.parse.failed":    "解析私钥失败",
	"cert.expired":             "证书已过期",
	"cert.not.yet.valid":       "证书尚未生效",
	"cert.key.mismatch":        "证书和私钥不匹配",
	"cert.pfx.convert.failed":  "PEM转PFX失败",
	"cert.jks.convert.failed":  "PFX转JKS失败",

	// Monitor template errors
	"monitor.template.read.failed": "模板文件读取失败",

	// General
	"success":                  "成功",
	"error":                    "错误",
	"invalid.command":          "无效的命令",
}
