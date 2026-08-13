# Mailer Microservice

A Go-based asynchronous mailer service designed to handle email sending tasks using RabbitMQ as a message broker and template-driven email generation. The idea for this project is to make a customizable mail service, it still is in WIP and is currently tailored to its twin project where most of the code was extracted/refactored.  

## 🏗️ Architecture & Project Structure
```
├── cmd/
│   └── server/          # Main application entry point
│       └── main.go
└── internal/            # Private application and library code
    ├── broker/          # Message broker interface and RabbitMQ implementation
    │   ├── broker.go
    │   └── rabbitmq.go
    ├── config/          # Configuration struct definitions and environment loaders
    │   ├── config_struct.go
    │   └── loader.go
    ├── data/            # Email templates and assets
    │   └── authmails/
    │       └── emailverification.go
    ├── logger/          # Logging abstractions and development logger
    │   ├── dev_logger.go
    │   └── logger.go
    ├── mailer/          # SMTP / Mail service logic
    │   └── mailer.go
    ├── consumer.go      # RabbitMQ consumer logic for background job processing
    └── errors.go        # Custom internal error definitions
```
## 🚀 Features

- **Asynchronous Processing:** Listens for incoming email tasks via **RabbitMQ**.
- **Template Support:** Out-of-the-box support for transactional emails (e.g., account verification).  
- **Environment Logger:** Built-in logging support tailored for development and production environments.
## 🛠️ Prerequisites
- **Go**: `1.20+` installed on your machine.
- **RabbitMQ**: A running instance (local or hosted).
## ⚙️ Configuration
Ensure your environment variables or config file (depending on your setup) are properly set before running the application:

|**Variable**|**Description**|
|---|---|
|`RABBITMQ_URL`|Connection string for RabbitMQ (e.g., `amqp://guest:guest@localhost:5672/`)|
|`SMTP_HOST`|Host address for your SMTP server|
|`SMTP_PORT`|Port for your SMTP server|
|`SMTP_USERNAME`|Username for SMTP authentication|
|`SMTP_PASSWORD`|Password for SMTP authentication|
|`APP_ENV`|Environment mode (`development` / `production`)
##  Getting Started

### 1. Clone the repository
```
git clone <your-repository-url>
cd <repository-folder>
```
### 2. Install dependencies
```
go mod download
```
### 3. Run the service
Start the mailer consumer service by running the entry point:
```
go run cmd/server/main.go
```
## 🧪 Usage

Once started, the application initializes the consumer and waits for messages published to the RabbitMQ queue. Ensure your producer pushes valid message payloads matching the contract expected in `internal/consumer.go`.