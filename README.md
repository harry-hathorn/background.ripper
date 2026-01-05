# Background Ripper
This is a simple console app written in Go. The idea is that if you have a series you like, you can rip screenshots from all the vidoes in a series, to create backgrounds for yourself.

It will use Nvidea GPU assistance if you have one. You can also run a number of concurrent workers to speed it up if you like.

## Requirements
You can run the docker container, or if you run the go directly, you will need Go and ffmpeg installed.

## Arguments
| Flag | Default | Description |
|------|---------|-------------|
| `-path` | `.` | Path to scan for video files |
| `-output` | `backgrounds` | Path to save screenshots |
| `-step` | `5` | Minutes between screenshots |
| `-workers` | `3` | Concurrent video processors |

## Execution
```
go run . --path /path-to-folder-with-videos --output /path-to-folder-that-screenshots-should-be-saved --workers 1 --steps 5
```

## Docker Build
You can use normal build, or cuda build if you have nvidia-container-toolkit.

### CPU-only (default)
```bash
docker build -t background-ripper .
```

### GPU-accelerated (CUDA)
Requires `nvidia-container-toolkit` on host.
```bash
docker build -f Dockerfile.cuda -t background-ripper:cuda .
```

## Docker Running

### CPU-only
```bash
docker run --rm \
  -v /path/to/videos:/videos \
  -v /path/to/output:/output \
  background-ripper
```

### GPU-accelerated
```bash
docker run --rm --gpus all \
  -v /path/to/videos:/videos \
  -v /path/to/output:/output \
  background-ripper:cuda
```

### Example with custom flags
```bash
docker run --rm \
  -v /my/videos:/videos \
  -v /my/output:/output \
  background-ripper -step 10 -workers 5
```
