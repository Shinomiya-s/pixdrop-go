# pixdrop-go

Local file sharing with no compression. Simple, fast, works on your local network.

## Features

- 📱 QR code for easy mobile access
- 📁 Drag & drop file upload
- 📊 Simple upload progress
- 🔄 Auto-refresh file list
- 💾 30GB max file size
- 🔒 Local network only (no cloud)

## Quick Start

```bash
# Install Go first: https://go.dev/dl/

# Clone and run
git clone https://github.com/Shinomiya-s/pixdrop-go.git
cd pixdrop-go
go mod tidy
go run .
```

Browser will open automatically. Scan the QR code with your phone to access.

## How to Use

1. **Start the server** - It auto-detects an available port
2. **Scan QR code** - Or open the displayed URL on your phone
3. **Upload files** - Drag & drop or click to select
4. **Download** - Click download button on any device

## Requirements

- Go 1.21+
- Devices on the same WiFi/network

## License

MIT
