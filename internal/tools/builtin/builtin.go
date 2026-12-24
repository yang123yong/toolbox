// Package builtin 汇总注册所有内置工具模块。
//
// 【新增一个工具模块的完整步骤】
//  1. 后端：在 internal/tools/<your-tool>/ 下新建包，实现 tools.Tool 接口；
//  2. 后端：在本文件 RegisterAll 中追加一行 r.Register(yourtool.New())；
//  3. 前端：在 frontend/src/tools/<your-tool>/ 下新建 Vue 页面组件；
//  4. 前端：在 frontend/src/tools/index.js 中登记「ID -> 组件」映射。
//
// 前后端以 tools.Info.ID 关联，全程无需修改框架代码。
package builtin

import (
	"toolbox/internal/tools"
	"toolbox/internal/tools/builtin/archiver"
	"toolbox/internal/tools/builtin/codeeditor"
	"toolbox/internal/tools/builtin/databaseclient"
	"toolbox/internal/tools/builtin/hashcalc"
	"toolbox/internal/tools/builtin/hexconvert"
	"toolbox/internal/tools/builtin/hj212"
	"toolbox/internal/tools/builtin/httpclient"
	"toolbox/internal/tools/builtin/imagebase64"
	"toolbox/internal/tools/builtin/jsonfmt"
	"toolbox/internal/tools/builtin/lanipscan"
	"toolbox/internal/tools/builtin/licenseissuer"
	"toolbox/internal/tools/builtin/logviewer"
	"toolbox/internal/tools/builtin/modbusdebugger"
	"toolbox/internal/tools/builtin/mqttclient"
	"toolbox/internal/tools/builtin/mqttserver"
	"toolbox/internal/tools/builtin/netip"
	"toolbox/internal/tools/builtin/petcare"
	"toolbox/internal/tools/builtin/pingtrace"
	"toolbox/internal/tools/builtin/portinspector"
	"toolbox/internal/tools/builtin/qrcode"
	"toolbox/internal/tools/builtin/quicknotepad"
	"toolbox/internal/tools/builtin/redisclient"
	"toolbox/internal/tools/builtin/screenshot"
	"toolbox/internal/tools/builtin/serialdebugger"
	"toolbox/internal/tools/builtin/socketsniffer"
	"toolbox/internal/tools/builtin/sshclient"
	"toolbox/internal/tools/builtin/staticserver"
	"toolbox/internal/tools/builtin/sysinfo"
	"toolbox/internal/tools/builtin/tcpdebugger"
	"toolbox/internal/tools/builtin/textdiff"
	"toolbox/internal/tools/builtin/timestampconv"
	"toolbox/internal/tools/builtin/w200pwatch"
	"toolbox/internal/tools/builtin/webbrowser"
	"toolbox/internal/tools/builtin/websocketdebugger"
)

// RegisterAll 把所有内置工具模块注册到注册中心。
func RegisterAll(r *tools.Registry) {
	r.Register(jsonfmt.New())
	r.Register(netip.New())
	r.Register(hj212.New())
	r.Register(lanipscan.New())
	r.Register(sysinfo.New())
	r.Register(timestampconv.New())
	r.Register(imagebase64.New())
	r.Register(w200pwatch.New())
	r.Register(quicknotepad.New())
	r.Register(codeeditor.New())
	r.Register(logviewer.New())
	r.Register(archiver.New())
	r.Register(staticserver.New())
	r.Register(tcpdebugger.New())
	r.Register(serialdebugger.New())
	r.Register(socketsniffer.New())
	r.Register(httpclient.New())
	r.Register(webbrowser.New())
	r.Register(hexconvert.New())
	r.Register(hashcalc.New())
	r.Register(textdiff.New())
	r.Register(portinspector.New())
	r.Register(qrcode.New())
	r.Register(pingtrace.New())
	r.Register(modbusdebugger.New())
	r.Register(mqttclient.New())
	r.Register(mqttserver.New())
	r.Register(redisclient.New())
	r.Register(databaseclient.New())
	r.Register(licenseissuer.New())
	r.Register(sshclient.New())
	r.Register(websocketdebugger.New())
	r.Register(petcare.New())
	r.Register(screenshot.New())
}
