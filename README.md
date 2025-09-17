# Financial Chat 💬📈

A real-time financial chat platform built with **Golang (Clean Architecture)**, **React + TypeScript**, and a **bot worker** that responds to stock commands (e.g., `/stock=AAPL`).  

This project was designed with **DDD principles**, **Clean Architecture**, and a **microservices**, using **Postgres**, **Redis**, and **RabbitMQ**.


# 🔑 Features

- User **signup** and **login** (JWT auth)  
- Join chat rooms and exchange messages in real time  
- Messages automatically broadcast via **WebSocket hub**  
- **Bot worker** that processes `/stock=TICKER` commands  
- Clean separation of **entities, use cases, repositories, and adapters**  
- **Unit tests** for entities and use cases  
- Fully containerized with **Docker Compose**

---

## ⚙️ Requirements

- Docker & Docker Compose (v2+)  
- Make (for builds/tests convenience)  

---

## 🚀 How to Run

  Clone the repository:
   git clone https://github.com/reangeline/go-financial-chat.git
   cd go-financial-chat
   git checkout main
   git pull
   make all

   This will:
	•	Run Go unit tests
	•	Build frontend and Go backends
	•	Start all services with docker-compose

Access the system:
	•	Frontend (React) → http://localhost:3000
	•	Backend API (Swagger) → http://localhost:8080/swagger/index.html
	•	RabbitMQ Management UI → http://localhost:15672 (guest/guest)

📖 Example Flow
	1.	Signup/Login → User creates an account and receives JWT
	2.	Join Chat → User connects to ws://localhost:8080/ws?room_id=...&token=JWT
	3.	Send Message → Messages broadcast in real time to all participants
	4.	Bot Command → User sends /stock=AAPL
	•	Chat publishes a job to RabbitMQ
	•	Bot consumes, fetches data from Stooq, and publishes response
	•	Response appears in chat as a bot message

👨‍💻 Author
    Renato Angeline
    Senior Software Engineer | Backend & Solution Architect
