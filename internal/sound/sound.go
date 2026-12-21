package sound

import (
	"sync"
)

var (
	mu sync.Mutex
	// alarmStop cancels a running alarm loop when closed.
	alarmStop chan struct{}

	// Hookable platform functions for tests.
	alarmOnceFn = playAlarmOnce
	alarmStopFn = stopPlatformAlarm
)

// Reminder plays a gentle notification sound once.
func Reminder() {
	go playReminder()
}

// StartAlarm begins a continuous alarm loop until StopAlarm is called.
func StartAlarm() {
	mu.Lock()
	if alarmStop != nil {
		// already running
		mu.Unlock()
		return
	}
	stop := make(chan struct{})
	alarmStop = stop
	playFn := alarmOnceFn
	mu.Unlock()

	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				playFn(stop)
				// brief check between repetitions so select can fire
				select {
				case <-stop:
					return
				default:
				}
			}
		}
	}()
}

// StopAlarm stops the current alarm loop immediately.
func StopAlarm() {
	mu.Lock()
	if alarmStop != nil {
		close(alarmStop)
		alarmStop = nil
	}
	stopFn := alarmStopFn
	mu.Unlock()

	stopFn()
}

// IsAlarmRunning reports whether the alarm is currently active.
func IsAlarmRunning() bool {
	mu.Lock()
	defer mu.Unlock()
	return alarmStop != nil
}

// Notify sends a desktop notification.
func Notify(title, body string) {
	notifyPlatform(title, body, false)
}

// NotifyUrgent sends an urgent desktop notification.
func NotifyUrgent(title, body string) {
	notifyPlatform(title, body, true)
}

// windowsToastScript returns a PowerShell script that displays a Windows toast
// notification reading title and body from TASKALARM_TITLE and TASKALARM_BODY
// environment variables, with a NotifyIcon balloon fallback.
func windowsToastScript(urgent bool) string {
	scenario := ""
	if urgent {
		scenario = ` scenario="alarm"`
	}
	return `$ErrorActionPreference = 'Stop'
$title = [System.Security.SecurityElement]::Escape($env:TASKALARM_TITLE)
$body  = [System.Security.SecurityElement]::Escape($env:TASKALARM_BODY)
try {
    [Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
    [Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
    $xml = New-Object Windows.Data.Xml.Dom.XmlDocument
    $xml.LoadXml('<toast` + scenario + `><visual><binding template="ToastText02"><text id="1">' + $title + '</text><text id="2">' + $body + '</text></binding></visual></toast>')
    $toast = New-Object Windows.UI.Notifications.ToastNotification $xml
    $appId = '{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe'
    [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($appId).Show($toast)
} catch {
    Add-Type -AssemblyName System.Windows.Forms
    $n = New-Object System.Windows.Forms.NotifyIcon
    $n.Icon = [System.Drawing.SystemIcons]::Information
    $n.Visible = $true
    $n.ShowBalloonTip(8000, $env:TASKALARM_TITLE, $env:TASKALARM_BODY, [System.Windows.Forms.ToolTipIcon]::Warning)
    Start-Sleep -Seconds 8
    $n.Dispose()
}`
}
