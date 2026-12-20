# Warehouse Barcode Helper

A small desktop companion to the Warehouse Barcode web app that gets labels to the Label Printer without the browser's print dialog. Media, Print Preset, Print Job and Print Batch mean the same here as in the web app's glossary.

## Language

**Helper**:
The companion program running on a Print Station that delivers a Print Batch from the web app to the Label Printer unchanged.
_Avoid_: Bridge, agent, print server, QZ

**Print Station**:
A computer with the web app open and one Label Printer plugged into it.
_Avoid_: Client, workstation, terminal

**Label Printer**:
The USB printer at a Print Station that prints labels from a Label Roll.
_Avoid_: Device, barcode printer, thermal printer

**Label Roll**:
Media wound on a roll, holding one or more labels side by side. A4 sticker sheets and audit sheets are not Label Rolls and never go through the Helper.
_Avoid_: Paper, sticker roll

**Media Tracking**:
How the Label Printer finds where each row of labels starts on a Label Roll: continuous, gap or black mark. It belongs to the Print Preset.
_Avoid_: Roll type, paper type, sensor mode
