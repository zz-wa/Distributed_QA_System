# GoProbe - Distributed QA System

GoProbe is a modern, distributed high-concurrency load testing platform designed for stability and ease of use. It features a robust Master-Worker architecture, a beautiful "Soft Dream" aesthetic Web Dashboard, and comprehensive metrics reporting.

![Dashboard](web/bg.png)

## 🚀 Features

- **Distributed Architecture**: Master-Worker design allows for horizontal scaling to generate massive load.
- **Modern Web Dashboard**: A newly redesigned "Soft Dream" aesthetic interface for managing tasks and viewing results.
- **Real-time Monitoring**: Track Request Per Second (RPS) and P99 Latency in real-time.
- **Resilient Worker Nodes**: Workers support dynamic port binding and automatic registration/reconnection.
- **RESTful API**: Full API support for automated integration.
- **Persistence**: SQLite integration for storing tasks, worker status, and test results.

## 🛠️ Tech Stack

- **Language**: Go (Golang)
- **Database**: SQLite (GORM)
- **Frontend**: HTML5, Vanilla JS, CSS3 (Glassmorphism & Soft Dream Design)
- **Communication**: HTTP/REST

## 📦 Installation

Prerequisites: Go 1.20+, GCC.

```bash
# Clone the repository
git clone https://github.com/zz-wa/Distributed_QA_System.git
cd Distributed_QA_System

# Install dependencies
go mod tidy
```

## ⚡ Quick Start

### 1. Start the Master Node
The Master node hosts the API and the Web Dashboard.
```bash
go build -o master_bin cmd/master/main.go
./master_bin -p 8082
```
Access the Dashboard at: [http://localhost:8082](http://localhost:8082)

### 2. Start Worker Node(s)
Workers generate the actual load. You can start multiple workers.
```bash
go build -o worker_bin cmd/worker/main.go
./worker_bin -master http://localhost:8082
```
*Note: Workers will automatically find an available port to listen on.*

### 3. Start Test Server (Optional)
A built-in test server to act as a target.
```bash
go build -o testserver_bin cmd/testserver/main.go
./testserver_bin -p 8080
```

## 📝 Usage

1. Open the Dashboard at `http://localhost:8082`.
2. Configure your test parameters (Target URL, Concurrency, Duration).
3. Click **"Start Stress Test ✨"**.
4. Watch the status change from `Pending` -> `Running` -> `Completed` and view the results.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
