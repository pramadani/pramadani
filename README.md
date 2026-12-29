<p align="center">
  <a href="https://pramadani.web.id">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="header-dark.svg">
      <img src="header-light.svg" alt="Ararya Pramadani. One VPS with five live services: Karali, Tw Builder, Flare Tunnel, Web Tunnel, and One Port." width="100%">
    </picture>
  </a>
</p>

<p align="center">
  <a href="https://pramadani.web.id"><img src="https://img.shields.io/badge/Website-pramadani.web.id-121720?style=flat-square" alt="Website"></a>
  <a href="https://www.linkedin.com/in/pramadani"><img src="https://img.shields.io/badge/LinkedIn-pramadani-2563eb?style=flat-square" alt="LinkedIn"></a>
  <a href="https://www.instagram.com/luftwaffll"><img src="https://img.shields.io/badge/Instagram-%40luftwaffll-525d6e?style=flat-square" alt="Instagram"></a>
</p>

I am a management trainee at **PT Pindad** and a Brawijaya University graduate. Outside work, I enjoy taking apart networking and software systems until I can build my own — the five services below grew out of that habit and all run live on a single **1-core, 2 GB RAM VPS**.

### Live on One VPS

| # | Project | What it does | Stack |
|---|---|---|---|
| `01` | **[Karali](https://karali.pramadani.web.id)** | WhatsApp bot & web workspace for media and PDFs — convert videos into stickers, GIFs, or voice notes, and merge, split, or compress PDFs | `Go` `React` `PostgreSQL` `ffmpeg` |
| `02` | **[Tw Builder](https://tw-builder.pramadani.web.id)** | Generates quarterly exam reports for PT Pindad straight from Markdown into print-ready PDF & DOCX — standalone Go engine with no LibreOffice or Chromium | `Go` `React` `TypeScript` `Bun` `PDF & DOCX` |
| `03` | **[Flare Tunnel](https://flare-tunnel.pramadani.web.id)** | Exposes local HTTP, TCP, and UDP services to the internet with no public IP or router setup, backed by Cloudflare Tunnel and a built-in relay | `Go` `Wails` `React` `Cloudflare Tunnel` `Android` |
| `04` | **[Web Tunnel](https://web-tunnel.pramadani.web.id)** | Peer-to-peer game & port sharing under one address — prioritizes direct LAN / UDP hole punching with automatic relay fallback and Ed25519 TLS 1.3 mTLS | `Go` `Wails` `P2P UDP/KCP` `TLS 1.3 mTLS` `Android` |
| `05` | **[One Port](https://one-port.pramadani.web.id)** | Lock-free multi-core TCP multiplexer serving SSH, Auto-HTTPS (ACME DNS-01), HTTP, and Raw TCP on a single VPS port, with Docker discovery & anti-lockout port 22 migration | `Go` `React` `Bun` `ACME DNS-01` `TCP Multiplexer` |

### Core Stack

| Layer | Tools |
|---|---|
| **Backend & Systems** | Go, PostgreSQL, SQLite, Cloudflare Tunnel, ACME DNS-01, KCP/UDP, TLS 1.3 mTLS |
| **Web & Apps** | Bun, Vite, React, TypeScript, Ant Design, Tailwind CSS, Wails (Linux · Windows · macOS), Android |
| **Infrastructure** | Docker Compose, Woodpecker CI, Nginx |

### Earlier Work

Projects from Brawijaya University and my internship at **BBPPMPV BOE Malang**:

| Repository | Summary |
|---|---|
| **[IoT Person Counter](https://github.com/pramadani/IoT_Person_Counter)** | Camera-based people counting system built during internship (2024) |
| **[YOLOv8 with DeepSparse](https://github.com/pramadani/Yolov8_with_Deepsparse)** | Experiments optimizing object detection inference for CPU efficiency |
| **[Kubernetes Note App](https://github.com/pramadani/Kubernetes-Note-App)** | Multi-tier note-taking application deployed on Kubernetes for cloud computing coursework |
| **[Microdot Note App](https://github.com/pramadani/Microdot_Note_App)** | Lightweight web application running directly on a Raspberry Pi Pico W |
