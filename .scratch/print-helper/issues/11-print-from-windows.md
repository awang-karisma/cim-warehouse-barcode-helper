# 11: Print from Windows

**What to build:** The same print and status requests work on a Windows Print Station with the KASSEN connected by USB. Start with a trial of how to send data unmodified and read the status reply on Windows, because the method is still undecided. Someone must be at a Windows PC with the printer.

**Blocked by:** 04 (Refuse to print when the printer isn't ready), 05 (Print one job at a time and report interruptions)

**Status:** ready-for-human

**Spec:** `../spec.md`

- [ ] The trial's findings are recorded in this ticket: methods tried, any driver needed, and whether the status reply can be read
- [ ] If the status reply can't be read, the user decides how to proceed before more is built
- [ ] The Windows printer connection works behind the same small interface, with no Windows-specific behaviour elsewhere in the delivery logic
- [ ] The existing automated tests pass on Windows
- [ ] A test label prints correctly on the KASSEN from Windows
- [ ] Each detectable problem, and unplugging the printer, gives the same failure code as on Linux

## Comments

**2026-12-21:** A first Windows connection is in `internal/printer/usb_windows.go`, so that a prerelease can be used for the trial. It has only been compiled, never run. It talks to Windows' USB printer driver (`usbprint.sys`) directly: that should send the data unchanged and allow the `~HS` reply to be read, whatever printer driver is installed. The print queue wasn't used, because it gives no dependable way to read a reply.

To try it, with the KASSEN connected by USB and a roll loaded:

1. Unpack the `windows-x86_64` zip from the prerelease. In PowerShell, in that folder, run `.\warehouse-barcode-helper.exe` and leave it open. Windows may warn about an unknown publisher.
2. In `%AppData%\warehouse-barcode-helper\settings.yaml`, add `  - http://localhost:5173` under `allowed_addresses:` and save. The PowerShell window says the settings were applied.
3. In a second PowerShell window, ask for the status, with the cover closed and then open:

   ```powershell
   Invoke-RestMethod http://127.0.0.1:17980/v1/status -Headers @{Origin='http://localhost:5173'} | ConvertTo-Json
   ```

4. With the cover closed, print one label:

   ```powershell
   Invoke-RestMethod http://127.0.0.1:17980/v1/print -Method Post -Headers @{Origin='http://localhost:5173'} -ContentType 'application/json' -Body '{"language":"zpl","data":"^XA^FO20,20^A0N,30,30^FDWindows 000123^FS^XZ"}'
   ```

Record what each step showed, the Windows version, and the driver that Device Manager shows for the printer. If the status says `printer_not_found`, its message and the driver's name are the most useful.
