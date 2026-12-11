# passOn

Simple file transfer project with two parts:

- Desktop app in Go (`Desktop/`)
- Android app in Kotlin (`Android/`)

## Project Structure

- `Desktop/`: Go sender/receiver binaries
- `Android/`: Android Studio project

## Desktop (Go)

### Requirements

- Go `1.25.1` (as declared in `Desktop/go.mod`)
- `yad` (used for desktop file picker)

Install `yad` on Ubuntu/Debian:

```bash
sudo apt install yad
```

### Run

From the repository root:

```bash
cd Desktop
```

Start receiver on PC (main listener, waits on port `9000`):

```bash
go run ./cmd/receiver
```

Desktop sender is optional (mainly for local desktop testing):

Send mode from desktop sender:

```bash
cd Desktop
go run ./cmd/sender 1
```

Receive mode from desktop sender:

```bash
cd Desktop
go run ./cmd/sender 2
```

## Current Usage Flow

- Main listener runs on PC: `Desktop/cmd/receiver`
- On phone, tapping Send lets you select files on the phone and sends them to PC
- On phone, tapping Receive asks PC side to send files, and file selection happens on PC

## Android

Open `Android/` in Android Studio and run the app on a device.

You can also build from terminal:

```bash
cd Android
./gradlew assembleDebug
```

## Current Network/Path Notes

The code currently uses fixed values:

- Android connects to `192.168.18.5:9000`
- Desktop receiver writes files to `/home/aayush/Documents/passStore/`

Before sharing or using on another machine, update these values in source code.

## Git

Build outputs and local machine files are already ignored (`build/`, `.gradle/`, `.idea/`, `local.properties`, etc.).
