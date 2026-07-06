package i18n

// enUS English message catalog
var enUS = map[string]string{
	// API response - success messages
	"add.success":              "Added successfully",
	"update.success":           "Updated successfully",
	"delete.success":           "Deleted successfully",
	"save.success":             "Saved successfully",
	"execute.success":          "Executed successfully",
	"stop.success":             "Stopped successfully",
	"send.success":             "Sent successfully",
	"test.success":             "Test successful",
	"import.success":           "Imported successfully",
	"upload.success":           "Uploaded successfully",
	"close.success":            "Closed successfully",
	"restart.success":          "Restarting...",
	"copy.success":             "Copied successfully",
	"operation.success":        "Operation successful",

	// API response - validation messages
	"id.required":              "ID is required",
	"name.required":            "Name cannot be empty",
	"type.required":            "Type cannot be empty",
	"config.required":          "Configuration cannot be empty",
	"param.error":              "Invalid parameters",
	"file.type.error":          "Only .db files are allowed",
	"upload.failed":            "File upload failed",
	"upload.too.large":         "File too large, maximum 10MB",
	"parse.failed":             "File parse failed",
	"save.failed":              "Failed to save file",
	"import.failed":            "File import failed",
	"email.required":           "Email cannot be empty",
	"ca.required":              "CA cannot be empty",
	"hmac.required":            "HmacEncoded cannot be empty",
	"mail.required":            "Mail cannot be empty",
	"plugin.name.required":     "Plugin name cannot be empty",

	// API response - error messages
	"resource.not.found":       "Requested resource not found",
	"page.load.failed":         "Page load failed",
	"cert.not.found":           "Certificate not found",
	"ca.not.found":             "CA not found",
	"account.not.found":        "Account not found",
	"unsupported.provider":     "Unsupported provider",
	"unsupported.test.provider":"Provider does not support testing",
	"unsupported.deploy":       "Unsupported deployment: %s",
	"unsupported.type":         "Unsupported type",
	"unsupported.method":       "Unsupported HTTP method",
	"unsupported.compress":     "Unsupported compression format",

	// Login messages
	"login.success":            "Login successful",
	"logout.success":           "Logged out successfully",
	"user.not.found":           "User not found",
	"password.error":           "Incorrect password",
	"login.too.many":           "Too many login attempts, please try again in 15 minutes",
	"captcha.error":            "Invalid captcha",
	"captcha.required":         "Captcha is required",

	// Monitor messages
	"monitor.add.success":      "Monitor added",
	"monitor.update.success":   "Monitor updated",
	"monitor.delete.success":   "Monitor deleted",
	"monitor.no.valid.data":    "No valid monitor data in file",

	// Workflow messages
	"workflow.add.success":     "Workflow added",
	"workflow.delete.success":  "Workflow deleted",
	"workflow.execute.success": "Workflow executed",
	"workflow.stop.success":    "Workflow stopped",

	// Access messages
	"access.test.success":      "Test request successful",

	// Setting messages
	"setting.save.success":     "Settings saved",
	"setting.shutdown":         "Shutting down...",
	"setting.restart":          "Restarting...",
	"data.upload.success":      "Data uploaded successfully",

	// Certificate messages
	"cert.create.success":      "Certificate created",
	"ca.root.create.success":   "Root CA created",
	"ca.intermediate.create.success": "Intermediate CA created",
	"ca.leaf.create.success":   "Certificate created",

	// Notification messages
	"notification.add.success": "Notification added",
	"notification.update.success": "Notification updated",
	"notification.delete.success": "Notification deleted",
	"notification.send.success":"Notification sent",

	// Deploy error messages (internal/cert/deploy)
	"deploy.cert.not.found":    "Certificate not found",
	"deploy.param.error":       "Parameter error: provider_id",
	"deploy.config.error":      "API configuration error",
	"deploy.domain.error":      "Parameter error: domain",
	"deploy.cert.key.error":    "Certificate error: key",
	"deploy.cert.pem.error":    "Certificate error: cert",
	"deploy.test.failed":       "Test request failed: %v",
	"deploy.create.failed":     "Create certificate failed: %v",
	"deploy.update.failed":     "Update certificate failed: %v",
	"deploy.fetch.instance.failed": "Failed to fetch region instance ID: %v",
	"deploy.fetch.domain.failed":   "Failed to fetch domain configuration: %v",
	"deploy.tencent.error":     "Tencent Cloud API error: %v",
	"deploy.tencent.failed":    "Certificate deployment failed: %v",
	"deploy.tencent.empty":     "Certificate deployment failed: empty response",
	"deploy.tencent.busy":      "Tencent Cloud has a deployment task in progress, new task not created. Task ID: %d",
	"deploy.ssh.parse.passkey.failed": "Failed to parse password-protected private key: %v",
	"deploy.ssh.parse.key.failed": "Failed to parse private key: %v",
	"deploy.ssh.no.auth":       "No valid authentication method provided",
	"deploy.ssh.cmd.pre.failed":"Pre-command execution failed: %v",
	"deploy.ssh.cmd.post.failed":"Post-command execution failed: %v",
	"deploy.ssh.remote.dir.failed": "Failed to create remote directory: %v",
	"deploy.ssh.remote.file.failed": "Failed to create remote file: %v",
	"deploy.ssh.remote.write.failed": "Failed to write remote file: %v",
	"deploy.ssh.dir.failed":    "Failed to create directory: %v",
	"deploy.ssh.write.failed":  "Failed to write file: %v",
	"deploy.ssh.session.failed":"Failed to create SSH session: %v",
	"deploy.ssh.connect.failed":"SSH connection failed: %v",
	"deploy.ssh.failed":        "SSH deployment failed: %v",
	"deploy.ssh.cmd.failed":    "Command execution failed: %v, %s",
	"deploy.ssh.cert.write.failed": "Failed to write certificate: %v",
	"deploy.ssh.key.write.failed":  "Failed to write private key: %v",
	"deploy.webhook.parse.failed":  "Webhook data parse failed",
	"deploy.webhook.failed":    "Webhook request failed",
	"deploy.webhook.status.error":  "Webhook returned error status code",
	"deploy.webhook.unsupported.method": "Unsupported HTTP method",
	"deploy.webhook.header.parse.failed": "Failed to parse request header",

	// Report/Notification error messages
	"report.dingtalk.failed":   "DingTalk request failed",
	"report.feishu.failed":     "Feishu request failed",
	"report.feishu.send.failed":"Feishu send failed",
	"report.not.found":         "Notification configuration not found",
	"report.type.error":        "Notification type error",
	"report.unsupported.type":  "Unsupported notification type",

	// Database errors
	"db.file.not.found":        "Error: specified database file does not exist",
	"db.table.create.failed":   "Failed to create table %s",
	"db.table.read.failed":     "Failed to read table %s data",

	// Logger errors
	"logger.dir.create.failed": "Failed to create log directory",
	"logger.open.failed":       "Failed to open log file",

	// Cert errors
	"cert.parse.failed":        "Failed to parse certificate",
	"cert.key.parse.failed":    "Failed to parse private key",
	"cert.expired":             "Certificate has expired",
	"cert.not.yet.valid":       "Certificate is not yet valid",
	"cert.key.mismatch":        "Certificate and private key do not match",
	"cert.pfx.convert.failed":  "Failed to convert PEM to PFX",
	"cert.jks.convert.failed":  "Failed to convert PFX to JKS",

	// Monitor template errors
	"monitor.template.read.failed": "Failed to read template file",

	// General
	"success":                  "Success",
	"error":                    "Error",
	"invalid.command":          "Invalid command",
}
