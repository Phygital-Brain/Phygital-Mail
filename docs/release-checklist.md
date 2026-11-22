# Pre-release checklist on real machines

After the backend process split ([ADR 0038](adr/0038-backend-process-owns-the-engine.md), #714), some behavior shows up only when a signed installer runs on a real machine. CI cannot test it. Before each release, run through this list on macOS and on Windows. If you have a Linux desktop, run the Linux section too. Each item says how to check and what counts as a pass. File one issue for each problem you find, and list them in the release PR.

Setup:

- Use the official signed installers. On macOS, use the Developer ID `.dmg` with the provisioning profile. On Windows, use both the installer and the MSIX.
- Prepare a test account that can receive mail. Also prepare a second mailbox that can send mail to it.
- To check processes: on macOS, `pgrep -lf phygital-mail`. On Windows, use Task Manager "Details" or `Get-Process Phygital Mail`. On Linux, `pgrep -af phygital-mail`. The backend command line has `--headless`. The UI process does not.

## Install, upgrade, uninstall (run on macOS, the Windows installer, and Windows MSIX)

- [ ] **Fresh install**: Install and open on a user that never had Phygital Mail. Add the test account. Pass: the window opens and mail arrives. The process list shows one backend and one UI.
- [ ] **Upgrade from the previous version**: Install the previous release first. Add an account, set background mail to "Always keep running", close the window, and leave the backend running. Then install the new version and open it. Pass: the old backend, which the UI started, is replaced by the new backend (the version from `--version` or "About" matches). Mail and notifications still work. Background mail is still "Always keep running", and the login item is still there.
- [ ] **Upgrade with a backend the user started**: Start an old backend by hand with `phygital-mail --headless`. Then open the new UI. Pass: this backend is not stopped. The UI tells the user that its version is wrong and that they must restart it themselves.
- [ ] **Upgrade does not lose or resend the outbox**: Before the upgrade, go offline, write a message, and click send so it stays in the outbox. After the upgrade, go online. Pass: the message is sent only once, the outbox is empty, and the recipient gets exactly one copy.
- [ ] **Uninstall**: Uninstall while the mode is "Always keep running" and the backend is running. On macOS, drag `Phygital Mail.app` to the Trash. On Windows, uninstall in "Settings > Apps". Pass: after uninstall, no Phygital Mail backend process remains. Phygital Mail is gone from "System Settings > General > Login Items" on macOS and from "Startup apps" in Windows Task Manager. After you log out and in again, Phygital Mail does not start.

## macOS

Notifications and permissions:

- [ ] **Notification permission is asked only once**: The first time a notification is needed after a fresh install. Pass: the permission prompt appears only once. "System Settings > Notifications" shows only one Phygital Mail, with the Phygital Mail name and icon. There is no second entry and no entry without an icon.
- [ ] **Backend notifications show the sender avatar**: Close the window and send mail to the test account from the other mailbox. Pass: the backend sends the notification. The sender avatar is on the left (a communication notification), and the title is Phygital Mail.
- [ ] **Verification code banner**: Close the window and send the test account a message that has a login verification code. Pass: the backend shows a code notification, and you can copy the code.
- [ ] **Backend does not show in the Dock or in Cmd+Tab**: Close the window and leave only the backend. Pass: Phygital Mail is in neither the Dock nor the app switcher.

Login item (`SMAppService`):

- [ ] **First registration**: Set background mail to "Always keep running". Pass: the system says there is a new login item (the user must allow it the first time). Phygital Mail appears in "System Settings > General > Login Items".
- [ ] **Login starts only the backend and the tray**: Keep "Always keep running", then log out and in. Pass: the backend and the menu bar icon start, and no window opens (the Dock icon may flash, which is fine). New mail that arrived before login still triggers notifications.
- [ ] **Turn off the login item in System Settings**: In "System Settings > General > Login Items", turn off Phygital Mail. Then open the Phygital Mail settings. Pass: under background mail it shows "Login launch for Phygital Mail is turned off in System Settings. Turn it on again there". After you log out and in, Phygital Mail does not start.

UI and backend:

- [ ] **Clicking a notification opens the UI in front**: With no UI process running, click a new-mail notification. Pass: the UI starts and the window comes to the front (the UI is started by a direct exec, so check that it is not buried behind other windows). The message that opens is the one from the notification.
- [ ] **Two quick clicks with a custom data directory**: Run the backend with `--data-dir` pointing to a test directory. With no UI running, click a notification twice quickly. Pass: only one UI window is left in the end. Two UIs may start first right now. If the second one does not hand its request to the first and exit, file an issue.

## Windows (run for both the installer and MSIX)

- [ ] **Native notifications**: Close the window and send mail to the test account. Pass: a notification pops up at the bottom right with the Phygital Mail name and icon. "Settings > System > Notifications" has only one Phygital Mail entry. Clicking the notification opens that message.
- [ ] **Verification code banner**: Close the window and send a message with a verification code. Pass: the backend shows a code notification.
- [ ] **Tray**: After you close the window, the tray icon is still there. Pass: "Open Phygital Mail" opens the window. The compose entry opens the compose window. "Quit and stop receiving mail" quits, and no Phygital Mail process remains.
- [ ] **MSIX login launch (`StartupTask`)**: Set background mail to "Always keep running", then switch back to another mode. Pass: in Task Manager "Startup apps", Phygital Mail changes to "Enabled" or "Disabled" to match. With "Always keep running", after you log out and in, only the backend and the tray run, with no window. This WinRT code has never run on a real machine, so file an issue for any error.
- [ ] **MSIX disabled in Task Manager**: In Task Manager "Startup apps", disable Phygital Mail. Then open the Phygital Mail settings. Pass: under background mail, a notice says that login launch is turned off in the system.
- [ ] **Run key for the installer build**: On the non-MSIX build, choose "Always keep running". Pass: `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` has an entry that points to `Phygital Mail.exe`. After you switch back to another mode, the entry is gone. After you log out and in, only the backend and the tray start.

## Linux

- [ ] **Backend stays and sends notifications**: Open Phygital Mail, set background mail to "Keep running after closing the window, stop on quit", close the window, and send mail. Pass: a desktop notification appears with the name Phygital Mail. On desktops that have a tray, the tray icon is still there.
- [ ] **Verification code banner**: Same as above, with a message that has a verification code. Pass: a code notification appears.
- [ ] **systemd user service**: Write `phygital-mail.service` as in the README section "Receive mail from login on Linux", run `systemctl --user enable --now phygital-mail`, then open the desktop app. Pass: the UI connects to this backend. After you quit the UI, `systemctl --user status phygital-mail` still shows active. After you log in again, the backend starts on its own and sends notifications.

## All platforms

Backend lifecycle:

- [ ] **UI starts and connects to the backend**: Open Phygital Mail when no backend is running. Pass: a `--headless` backend starts, the UI connects to it, and mail works.
- [ ] **Quit stops only a backend the UI started**: Click "Quit" once with a UI-started backend, and once with a backend started by hand with `phygital-mail --headless`. Pass: the first backend exits. The second stays.
- [ ] **Backend crash**: With the UI open, kill the backend process (`kill -9`, or end the task in Task Manager). Pass: the UI shows "The Phygital Mail background process quit unexpectedly. Open Phygital Mail again to restart it." When you open Phygital Mail again, the backend starts again.
- [ ] **Startup error dialogs**: Open the same data directory in two cases. In the first, another Phygital Mail is already using it, and you open it with another executable or as another user. In the second, you make the data directory unreadable. Pass: the dialogs "Phygital Mail is already running" and "Phygital Mail cannot open the data directory" appear, instead of a silent exit.

Closing the window and background mail (try closing the window and quitting in each of the three modes):

- [ ] **Stop after closing the window**: After you close the window. Pass: the UI and the backend both exit, no Phygital Mail process remains, and no more notifications arrive.
- [ ] **Keep running after closing the window, stop on quit**: After you close the window, the UI hides first, and the backend stays and sends notifications. After you click "Quit" in the tray, all Phygital Mail processes exit.
- [ ] **Always keep running**: After you close the window and after "Quit", the backend stays and sends notifications. The tray has "Quit and stop receiving mail", and clicking it also exits the backend. If the UI has already exited (the window was closed for 5 minutes, or login started only the backend), "Quit" in the tray has no UI to close, so the backend exits with it.
- [ ] **Closing the window hides first, then the UI process exits after 5 minutes**: Close the window in the last two modes. Pass: within 5 minutes, reopening from the tray, the Dock, or a notification click shows the window at once, and the UI process is the same one (the PID does not change). After the window has been hidden for 5 minutes, the UI process without `--headless` and its WebView child processes both exit, and the backend stays and sends notifications. If a compose window is open at that moment, the UI waits until the last compose window closes before it exits.

MCP send confirmation:

- [ ] **MCP send with no UI**: Set "Send via MCP" to require confirmation, close the window, and have an AI tool send a message through `phygital-mail mcp`. Pass: a notification appears that only says a send is waiting for confirmation. It has no mail content such as recipients, subject, or body. Clicking it opens the UI and shows the confirmation card, and the card lists the recipients. The message is not sent before you confirm.
