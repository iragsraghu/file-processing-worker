# 🧪 File Processing Worker – Coding Challenge

Welcome to the technical challenge! This task simulates part of a high-performance, modular file migration system designed to handle large-scale data processing across distributed environments.

---

## 🚀 Objective

Your task is to implement a **concurrent file processing worker** in **Go**. This worker will scan an input directory for incoming data folders, process the contained files in parallel, and log results using atomic and safe operations.

---

## 📂 Folder Workflow

- Input directory: `./input/`
- Process folders starting with prefix: `r_<id>/` (e.g., `r_001/`)
- Each folder contains one or more files to be processed

---

### ✅ Processing Steps

1. **Scan** the `./input/` directory for folders matching `r_*`
2. **For each folder**:
   - Process each file **in parallel** using Go's concurrency features
   - For each file:
     - Read file
     - Calculate `md5` hash
     - Capture timestamp
     - Record success or error
   - Log all results into a `log.json` file (see format below)
   - **Rename the folder**:
     - To `d_<id>/` if all files processed successfully
     - To `f_<id>/` if any file failed

---

## 🧰 Requirements

- Language: **Go**
- Use **only the Go standard library**
- Compute file hash using `crypto/md5`
- Write logs in `JSON` format using `encoding/json`
- Process files concurrently using `goroutines`, `channels`, or worker pools
- Ensure **atomicity**:
  - First write logs to `log.tmp`, then rename to `log.json`
  - Use `os.Rename` to move/rename folders without race conditions
- Handle unreadable files gracefully – don’t crash the program

---

## 📋 Log File Format (`log.json`)

Example `log.json` structure (one per processed folder):

```json
[
  {
    "filename": "document1.txt",
    "status": "success",
    "md5": "4d186321c1a7f0f354b297e8914ab240",
    "timestamp": "2025-04-16T15:22:10Z"
  },
  {
    "filename": "broken.pdf",
    "status": "error",
    "error": "failed to read file: permission denied",
    "timestamp": "2025-04-16T15:22:12Z"
  }
]
```

## 💻 Live Coding Session Expectations
During the live session, please:

- Set up the project structure (live or explain quickly)
- Implement and talk through:
  - Folder scanning
  - Concurrent file processing
  - Atomic log writing
  - Folder renaming
- Highlight your design decisions around:
  - Concurrency
  - Error handling
  - Atomicity and filesystem safety
- Optionally: describe how you'd scale this to a production-level system


## 🧠 Tips
- Use sync.WaitGroup or a worker pool to handle parallel file operations
- Limit the number of concurrent file handlers (e.g., with a semaphore channel)
- Use filepath.WalkDir or os.ReadDir for scanning directories
- Handle errors per file, not globally


## 📦 Example Folder Structure

Before:
```
project-root/
├── input/
│   ├── r_001/
│   │   ├── file1.txt
│   │   ├── file2.pdf
│   ├── r_002/
│   │   ├── image.png
│   │   ├── notes.docx
│
├── main.go
├── README.md
```

after:
```
project-root/
├── input/
│   ├── d_001/
│   │   ├── file1.txt
│   │   ├── file2.pdf
│   │   ├── log.json
│   ├── d_002/
│   │   ├── image.png
│   │   ├── notes.docx
│   │   ├── log.json

```

After Partial/Failed Processing
```
project-root/
├── input/
│   ├── f_001/
│   │   ├── file1.txt
│   │   ├── unreadable_file.xyz
│   │   ├── log.json
```


## Sample Folder Example
```
  mkdir -p input/r_001 input/r_002
  echo "hello" > input/r_001/file1.txt
  echo "world" > input/r_001/file2.pdf
  echo "broken file" > input/r_001/unreadable_file.xyz
  chmod 000 input/r_001/unreadable_file.xyz
  echo "sample" > input/r_002/image.png
  echo "doc" > input/r_002/notes.docx
```