# HLS Video Converter & Encryption Service

A high-performance Go-based REST API service for converting video files to HLS (HTTP Live Streaming) format with optional AES-GCM encryption. Built with clean architecture principles using Fiber web framework.

## 🎯 Features

- **Video to HLS Conversion**: Convert any video format to HLS streaming format with optimized settings
- **Segment Encryption**: Encrypt HLS segments using AES-GCM encryption for secure video delivery
- **UUID-based Management**: Automatic video identification using UUID
- **RESTful API**: Clean and simple API endpoints for all operations
- **Metadata Generation**: Automatic generation of encryption metadata and playlists
- **Static File Serving**: Built-in static file server for HLS segments and videos
- **CORS Support**: Configured for cross-origin requests
- **Large File Support**: Handles files up to 500MB

## 📋 Table of Contents

- [Architecture](#-architecture)
- [Prerequisites](#-prerequisites)
- [Installation](#-installation)
- [Configuration](#-configuration)
- [API Endpoints](#-api-endpoints)
- [Usage Examples](#-usage-examples)
- [Project Structure](#-project-structure)
- [How It Works](#-how-it-works)
- [Encryption Details](#-encryption-details)
- [Development](#-development)
- [Contributing](#-contributing)

## 🏗️ Architecture

The project follows **Clean Architecture** principles with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────┐
│                     Presentation Layer                   │
│                    (API Handlers)                        │
├─────────────────────────────────────────────────────────┤
│                      Use Case Layer                      │
│                   (Business Logic)                       │
├─────────────────────────────────────────────────────────┤
│                    Infrastructure Layer                  │
│              (FFmpeg, File System, etc.)                 │
└─────────────────────────────────────────────────────────┘
```

### Layers:

- **cmd/**: Application entry point and server configuration
- **internal/**: Core business logic and internal packages
  - **config/**: Configuration management
  - **delivery/**: HTTP handlers and DTOs
  - **usecase/**: Business logic implementation
- **pkg/**: Reusable packages (encryption, conversion, file operations)

## 🔧 Prerequisites

- **Go 1.24.10** or higher
- **FFmpeg** installed and available in PATH
  ```bash
  # macOS
  brew install ffmpeg

  # Ubuntu/Debian
  sudo apt update && sudo apt install ffmpeg

  # Windows (using Chocolatey)
  choco install ffmpeg
  ```

## 📦 Installation

1. **Clone the repository:**
   ```bash
   git clone <repository-url>
   cd test_hls_converter
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Create required directories:**
   ```bash
   mkdir -p stored/video stored/hls stored/encrypted_hls
   ```

4. **Create `.env` file:**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

## ⚙️ Configuration

Create a `.env` file in the root directory with the following variables:

```env
PORT=8080
VIDEO_PATH=./stored/video
HLS_PATH=./stored/hls
ENCRYPTED_HLS_PATH=./stored/encrypted_hls
ENCRYPTION_KEY=your-32-character-encryption-key-here
```

### Configuration Parameters:

| Parameter | Description | Default |
|-----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `VIDEO_PATH` | Directory for uploaded videos | `./stored/video` |
| `HLS_PATH` | Directory for HLS segments | `./stored/hls` |
| `ENCRYPTED_HLS_PATH` | Directory for encrypted segments | `./stored/encrypted_hls` |
| `ENCRYPTION_KEY` | AES encryption key (must be 16, 24, or 32 bytes) | *required* |

⚠️ **Security Note**: The `ENCRYPTION_KEY` should be:
- Exactly 16, 24, or 32 characters for AES-128, AES-192, or AES-256
- Kept secret and never committed to version control
- Changed in production environments

## 🚀 API Endpoints

### 1. Convert Video to HLS

Convert a video file to HLS format without encryption.

**Endpoint:** `POST /convert-to-hls`

**Content-Type:** `multipart/form-data`

**Parameters:**
- `video` (file, required): Video file to convert

**Response:**
```json
{
  "code": 200,
  "status": "success",
  "message": "Video converted to HLS",
  "data": {
    "video_name": "uuid.mp4",
    "playist_path": "/path/to/playlist.m3u8",
    "original_video_name": "original.mp4",
    "video_url": "/video/uuid.mp4",
    "hls_url": "/hls/uuid/uuid_playlist.m3u8"
  },
  "error": ""
}
```

---

### 2. Convert Video to Encrypted HLS

Convert a video file to HLS format with AES-GCM encryption on each segment.

**Endpoint:** `POST /convert-to-hls-encrypted`

**Content-Type:** `multipart/form-data`

**Parameters:**
- `video` (file, required): Video file to convert and encrypt

**Response:**
```json
{
  "code": 200,
  "status": "success",
  "message": "Video converted to HLS",
  "data": {
    "video_name": "uuid.mp4",
    "playist_path": "/encrypted-hls/uuid/uuid_playlist.m3u8",
    "original_video_name": "original.mp4",
    "video_url": "/video/uuid.mp4",
    "hls_url": "/encrypted-hls/uuid/uuid_playlist.m3u8"
  },
  "error": ""
}
```

**Generated Files:**
- Encrypted `.ts` segments (Base64-encoded)
- Modified `.m3u8` playlist
- `{uuid}_metadata.json` with encryption details

---

### 3. Encrypt Existing HLS Video

Encrypt an already converted HLS video by its UUID.

**Endpoint:** `POST /encrypt-video-by-id/:video_id`

**Parameters:**
- `video_id` (path, required): UUID of the video to encrypt

**Response:**
```json
{
  "code": 200,
  "status": "success",
  "message": "Video encrypted",
  "data": {
    "video_name": "uuid",
    "playist_path": "/encrypted-hls/uuid/uuid_playlist.m3u8",
    "hls_url": "/encrypted-hls/uuid/uuid_playlist.m3u8"
  },
  "error": ""
}
```

---

### Static File Routes

The following routes serve static files:

- `/video/*` - Original video files
- `/hls/*` - Unencrypted HLS segments and playlists
- `/encrypted-hls/*` - Encrypted HLS segments, playlists, and metadata

## 💡 Usage Examples

### Using cURL

**1. Convert to HLS:**
```bash
curl -X POST http://localhost:8080/convert-to-hls \
  -F "video=@/path/to/video.mp4"
```

**2. Convert to Encrypted HLS:**
```bash
curl -X POST http://localhost:8080/convert-to-hls-encrypted \
  -F "video=@/path/to/video.mp4"
```

**3. Encrypt Existing Video:**
```bash
curl -X POST http://localhost:8080/encrypt-video-by-id/9c7efb97-a6ad-4f92-9128-ec0d5801376c
```

### Using JavaScript/Fetch

```javascript
// Convert to HLS
const formData = new FormData();
formData.append('video', videoFile);

const response = await fetch('http://localhost:8080/convert-to-hls', {
  method: 'POST',
  body: formData
});

const result = await response.json();
console.log(result.data.hls_url);
```

### Playing HLS Videos

**Unencrypted HLS (using Video.js):**
```html
<video id="video" class="video-js" controls>
  <source src="http://localhost:8080/hls/uuid/uuid_playlist.m3u8" type="application/x-mpegURL">
</video>

<script src="https://vjs.zencdn.net/7.20.3/video.min.js"></script>
<script>
  var player = videojs('video');
</script>
```

**Encrypted HLS:**
For encrypted videos, you'll need a custom player that:
1. Fetches the metadata JSON
2. Decrypts each segment using the nonce and key
3. Feeds decrypted segments to the video player

See the [Encryption Details](#-encryption-details) section for implementation guidance.

## 📁 Project Structure

```
test_hls_converter/
├── cmd/
│   └── api.go                          # Server setup and routing
├── internal/
│   ├── config/
│   │   └── config.go                   # Configuration loader
│   ├── delivery/
│   │   ├── api/
│   │   │   └── video_handler.go        # HTTP handlers
│   │   └── dto/
│   │       └── video_dto.go            # Data transfer objects
│   ├── domain/                         # Domain models (empty for now)
│   ├── infrastructure/
│   │   └── usecase/
│   │       └── video_usecase.go        # Use case implementation
│   └── usecase/
│       └── video_usecase.go            # Use case interface
├── pkg/
│   ├── generate_playlist.go            # Playlist generation
│   ├── hls_convertion.go               # FFmpeg conversion
│   ├── response.go                     # API response helper
│   ├── save_file.go                    # File operations
│   ├── save_metadata.go                # Metadata persistence
│   └── video_encryption.go             # AES-GCM encryption
├── stored/
│   ├── video/                          # Original uploaded videos
│   ├── hls/                            # Unencrypted HLS segments
│   └── encrypted_hls/                  # Encrypted HLS segments
├── main.go                             # Application entry point
├── go.mod                              # Go module definition
└── .env                                # Environment configuration
```

## 🔍 How It Works

### 1. Video Upload & Conversion Flow

```
Upload Video → Save with UUID → FFmpeg Conversion → Generate HLS Segments → Return URLs
```

**FFmpeg Conversion Settings:**
- **Video Codec**: H.264 (libx264)
- **Preset**: Medium (balance of speed/quality)
- **CRF**: 23 (quality level)
- **Profile**: Main (compatibility)
- **Pixel Format**: yuv420p (maximum compatibility)
- **Audio Codec**: AAC at 128k
- **Segment Duration**: 6 seconds
- **Playlist Type**: VOD (Video on Demand)

### 2. Encryption Flow

```
HLS Segments → AES-GCM Encryption → Base64 Encoding → Save + Generate Metadata → Modified Playlist
```

**For Each Segment:**
1. Read the `.ts` segment file
2. Generate a random nonce (12 bytes for GCM)
3. Encrypt using AES-GCM with the configured key
4. Base64 encode the encrypted data (nonce prepended)
5. Save as text file with same name
6. Store nonce and filename in metadata JSON

### 3. Metadata JSON Structure

```json
{
  "segments": [
    {
      "filename": "/encrypted-hls/uuid/segment_00000.ts",
      "nonce": "hexadecimal-nonce-value",
      "index": 0
    }
  ],
  "total_segments": 92,
  "key_id": "default-key"
}
```

## 🔐 Encryption Details

### AES-GCM Encryption

The service uses **AES-GCM (Galois/Counter Mode)** which provides:
- ✅ Authenticated encryption (prevents tampering)
- ✅ High performance
- ✅ Built-in authentication tag
- ✅ No padding required

### Encryption Process

1. **Key Derivation**: Uses the key from `ENCRYPTION_KEY` environment variable
2. **Nonce Generation**: Random 12-byte nonce per segment (GCM standard)
3. **Encryption**: `ciphertext = AES-GCM-Encrypt(plaintext, key, nonce)`
4. **Format**: `encrypted_data = nonce || ciphertext || tag`
5. **Encoding**: Base64 encode the entire blob

## 🛠️ Development

### Running the Server

```bash
# Run directly
go run main.go api

# Build and run
go build -o hls_converter
./hls_converter api
```

### Code Structure Guidelines

- Keep handlers thin - business logic belongs in use cases
- Use DTOs for data transfer between layers
- Keep packages in `pkg/` stateless and reusable
- Follow Go naming conventions

### Adding a New Endpoint

1. Add handler method in `internal/delivery/api/video_handler.go`
2. Add business logic in `internal/infrastructure/usecase/video_usecase.go`
3. Register route in `cmd/api.go`
4. Add DTO if needed in `internal/delivery/dto/video_dto.go`
