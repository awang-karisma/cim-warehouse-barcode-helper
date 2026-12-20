---
title: "Install and fix the Helper"
description: "Set up the Warehouse Barcode Helper on a Linux Print Station, change its settings and solve common problems."
---

The Warehouse Barcode Helper prints labels from the web app without the browser's print window. Install it on each Print Station, the computer with the Label Printer plugged in. This page is for administrators, and for Linux.

## Install

You need a Linux desktop with systemd, and a ZPL Label Printer connected by USB. Sign in as the person who prints, and don't use `sudo`.

1. Download `warehouse-barcode-helper-linux-x86_64-….tar.gz` from the Helper's releases on GitHub.
2. In a terminal, in the download folder, run:

   ```sh
   tar -xzf warehouse-barcode-helper-linux-x86_64-*.tar.gz
   ./warehouse-barcode-helper install
   ```

3. [Add the web app's address](#change-the-settings) to the settings file. No website can print until you do.
4. Open direct printing in the web app. If the browser asks whether the site can access other apps on this device, choose **Allow** and tick the box to remember it.
5. Print one label and check it.

The Helper starts right away and at every login. The install command shows where everything is:

| What | Where |
| --- | --- |
| Program | `~/.local/bin/warehouse-barcode-helper` |
| Settings | `~/.config/warehouse-barcode-helper/settings.yaml` |
| Log | `journalctl --user -u warehouse-barcode-helper` |

### Update

Download the newer version and run the same two commands. The old Helper finishes the labels it is sending, and your settings are kept. To see the installed version:

```sh
~/.local/bin/warehouse-barcode-helper -version
```

### Uninstall

```sh
~/.local/bin/warehouse-barcode-helper uninstall
```

This removes the program and stops it starting at login. It keeps the settings file and shows where it is.

## Change the settings

Choose **Settings** in the tray menu, or open the settings file in any text editor. Changes apply when you save, without a restart.

```yaml
allowed_addresses:
  - https://labels.example.com
  - http://localhost:3000
port: 17980
printer: KASSEN E4602
```

| Setting | Meaning |
| --- | --- |
| `allowed_addresses` | Web addresses that may print. Write only the scheme, host and, if it has one, port: `https://labels.example.com`, not `https://labels.example.com/app`. |
| `port` | Port the Helper listens on, normally `17980`. The web app must use the same one, so change it only with the web app's developer. |
| `printer` | Manufacturer and model of the printer to use. Leave it out to use the only connected ZPL printer. |

If the file has a mistake, the previous settings stay active and the tray shows what is wrong.

## Read the tray

Click the label icon in the desktop's tray. The menu has **Status**, **Settings** and **Quit**.

| Status | What to do |
| --- | --- |
| `checking the printer` | Wait a few seconds. The Helper has just started. |
| `ready` | Nothing. But check that a roll is loaded: the KASSEN E4602 doesn't report a missing one. |
| `printing` | Nothing. New labels wait their turn. |
| `the cover of … is open` | Close the cover. |
| `… is out of paper` | Load a Label Roll. |
| `… is paused` | Resume the printer. |
| `the printer isn't answering` | See [The printer isn't answering](#the-printer-isnt-answering). |
| `no USB printer is connected and switched on`, or another message about a printer that wasn't found | See [The printer isn't found](#the-printer-isnt-found). |
| `settings error: …` | See [The settings have an error](#the-settings-have-an-error). |
| `quitting after the current job` | Wait. The Helper closes after the labels it is sending. |

The status can be about 10 seconds behind.

**Quit** finishes the labels being sent and drops the ones still waiting. The Helper then stays closed until the next login. To start it sooner:

```sh
systemctl --user start warehouse-barcode-helper
```

Some desktops have no tray. The Helper still prints without one.

## Solve a problem

### The web app can't reach the Helper

The web app can't tell these causes apart, so check them in order:

1. **The Helper isn't running.** Look at the tray, or run the command below. If it isn't `active (running)`, start it with the command above.

   ```sh
   systemctl --user status warehouse-barcode-helper
   ```

2. **The browser blocked it.** Open the web app in a new tab and choose **Allow** when asked. If the browser doesn't ask, look for the blocked permission in its settings for the site.
3. **The address isn't allowed.** Compare the address in the browser with `allowed_addresses`. `http` and `https` are different, and so are addresses with and without `www` or a port.
4. **The port is different** from the one the web app uses.
5. **The settings had an error when the Helper started.** Every website is refused until it's fixed.

### The printer isn't found

- Check that the printer is switched on and its USB cable is plugged in. The Helper finds it again without a restart.
- If several ZPL printers are connected, set `printer` in the settings to the name the status shows.
- If `printer` is set, check that it matches the printer's name.

### The printer isn't answering

Switch the printer off and on. If that doesn't help, close other programs that print to it, such as QZ Tray, because only one program can use it at a time.

### The settings have an error

The status gives the line and the problem. Fix it and save. Common mistakes:

- A web address with a path, or without `https://` or `http://`.
- An address without `- ` in front of it.
- A port that another program is using. The Helper stays on its old port until the new one is free.

### The web app says it printed, but nothing came out

Success only means the printer accepted the data. Check that a Label Roll is loaded and the cover is closed, then print the missing labels again. The KASSEN E4602 accepts labels even without a roll.

### Labels drift further with every row

The Print Preset's Media Tracking doesn't match the roll: continuous, gap or black mark. Ask the web app's administrator to change it. After switching to another type of roll, the printer may also need its sensor calibrated. Check the printer's manual.

### Some labels may have printed twice or not at all

If the web app says that some labels may have printed, check the labels that came out before printing again. The Helper never sends anything twice by itself.

## Read the log

```sh
journalctl --user -u warehouse-barcode-helper
```

The log has the time, size and result of each print, and any errors. It never contains what was on the labels, so you can share it when asking for help.
