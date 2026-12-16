# DroidScope

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white)
![ADB](https://img.shields.io/badge/ADB-3DDC84?style=flat&logo=android&logoColor=white)
![Platform](https://img.shields.io/badge/Platform-Android-3DDC84?style=flat&logo=android&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-blue?style=flat)

A lightweight Android device inspection tool built with Go and ADB.

### Features

- ADB availability check
- Battery information
- Battery status and health
- Temperature and voltage monitoring

### Requirements

- [Go](https://go.dev/dl/)
- [Android Debug Bridge (ADB)](https://developer.android.com/tools/adb)
- USB debugging enabled on your Android device

### Usage

```bash
git clone https://github.com/SMHO179/DroidScope.git
cd DroidScope
go run ./cmd/droidscope
```

To build a standalone binary:

```bash
go build -o droidscope ./cmd/droidscope
```

---

**DroidScope** is an open-source project licensed under the [MIT License](LICENSE).
