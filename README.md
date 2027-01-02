<p align="center">
  <a href="https://pramadani.web.id"><picture><source media="(max-width: 1011px) and (prefers-color-scheme: dark)" srcset="assets/banner-compact-dark.svg"><source media="(max-width: 1011px)" srcset="assets/banner-compact-light.svg"><source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg"><img src="assets/banner-light.svg" alt="Pramadani. Connecting devices, chats, and documents." width="100%"></picture></a>
</p>

<p align="center">
  <a href="https://pramadani.web.id"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/menu-website-dark.svg"><img src="assets/menu-website-light.svg" alt="Open the Pramadani website"></picture></a>
  <a href="#projects"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/menu-projects-dark.svg"><img src="assets/menu-projects-light.svg" alt="Go to Projects on this page"></picture></a>
  <a href="#open-source"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/menu-open-source-dark.svg"><img src="assets/menu-open-source-light.svg" alt="Go to Open source on this page"></picture></a>
  <a href="https://www.linkedin.com/in/pramadani"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/menu-linkedin-dark.svg"><img src="assets/menu-linkedin-light.svg" alt="Open the LinkedIn profile of Pramadani"></picture></a>
</p>

I'm a management trainee at PT Pindad. After work I build tools that connect devices, chats, and documents, mostly in Go.

## Projects

<p align="center">
  <a href="https://karali.pramadani.web.id"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-karali-dark.svg"><img src="assets/card-karali-light.svg" alt="Karali: send a video on WhatsApp, get a sticker back. Open the Karali site." width="420"></picture></a>
  <a href="https://tw-builder.pramadani.web.id"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-tw-builder-dark.svg"><img src="assets/card-tw-builder-light.svg" alt="Tw Builder: write in Markdown, get a PDF and DOCX report. Open the Tw Builder site." width="420"></picture></a>
  <a href="https://flare-tunnel.pramadani.web.id"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-flare-tunnel-dark.svg"><img src="assets/card-flare-tunnel-light.svg" alt="Flare Tunnel: open programs on your home computer from anywhere. Open the Flare Tunnel site." width="420"></picture></a>
  <a href="https://web-tunnel.pramadani.web.id"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-web-tunnel-dark.svg"><img src="assets/card-web-tunnel-light.svg" alt="Web Tunnel: play with friends without a public IP or any router setup. Open the Web Tunnel site." width="420"></picture></a>
  <a href="https://one-port.pramadani.web.id"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-one-port-dark.svg"><img src="assets/card-one-port-light.svg" alt="One Port: one port for every service on your VPS. Open the One Port site." width="420"></picture></a>
  <a href="https://pramadani.web.id/file-storage/"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-file-storage-dark.svg"><img src="assets/card-file-storage-light.svg" alt="File Storage: keep files on a computer of your own. Open the File Storage page." width="420"></picture></a>
  <a href="https://pramadani.web.id/duplicate-finder/"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-duplicate-finder-dark.svg"><img src="assets/card-duplicate-finder-light.svg" alt="Duplicate Finder: find copies, even in another format or quality. Open the Duplicate Finder page." width="420"></picture></a>
  <a href="https://pramadani.web.id/compress/"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-compress-dark.svg"><img src="assets/card-compress-light.svg" alt="Compress: make files smaller, with every result checked. Open the Compress page." width="420"></picture></a>
  <a href="https://pramadani.web.id/app-storage/"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/card-app-storage-dark.svg"><img src="assets/card-app-storage-light.svg" alt="App Storage: keeps my releases and Docker images. Open the App Storage page." width="420"></picture></a>
</p>

<details>
<summary><b>What are they built with?</b></summary>

- **Karali:** Go, React, PostgreSQL, ffmpeg, and Ghostscript.
- **Tw Builder:** Go, React, and TypeScript. The server doesn't need LibreOffice or Chromium.
- **Flare Tunnel:** Go, Wails, React, and Cloudflare Tunnel. Runs on Windows, Linux, and Android.
- **Web Tunnel:** Go, Wails, React, KCP, and TLS 1.3. Runs on Windows, Linux, and Android.
- **One Port:** Go and React. Runs on Linux or in Docker.
- **File Storage:** Go, Wails, React, and SQLite. Runs on Windows and Linux, and the client also on Android.
- **Duplicate Finder:** Go, Wails, and React, with FFmpeg and PyMuPDF if you install them. Runs on Windows.
- **Compress:** Go, Wails, React, and libwebp, with FFmpeg and PyMuPDF if you install them. Runs on Windows.
- **App Storage:** Go and SQLite. Runs in Docker.

</details>

The code for these nine is private, but anyone can open their sites. Using Tw Builder needs an approved account.

## How a change goes live

<p align="center">
  <a href="https://pramadani.web.id"><picture><source media="(max-width: 1011px) and (prefers-color-scheme: dark)" srcset="assets/pipeline-compact-dark.svg"><source media="(max-width: 1011px)" srcset="assets/pipeline-compact-light.svg"><source media="(prefers-color-scheme: dark)" srcset="assets/pipeline-dark.svg"><img src="assets/pipeline-light.svg" alt="A push to GitHub starts tests and builds on my PC. App Storage keeps the results, the VPS runs them, and visitors reach them through Flare Tunnel and One Port."></picture></a>
</p>

A push to `main` is all I do by hand.

- **Build:** Woodpecker runs tests and builds for Linux, Windows, and Android side by side on my PC, and BuildKit makes the Docker images.
- **Store:** App Storage is my own registry and release server. Only the layers that changed are sent.
- **Run:** The VPS has 1 core and 2 GB of RAM, so it only pulls images and starts them with Docker Compose. Health checks tell whether they work.
- **Connect:** Flare Tunnel manages the Cloudflare Tunnel, and One Port shares one public port between SSH, HTTPS, and more.
- **Rebuild:** The server is written down in Ansible, including the move to another one.

## Open source

- [**IoT Person Counter**](https://github.com/pramadani/IoT_Person_Counter) counts people on camera, an internship project from 2024. Python, Streamlit, and YOLO.
- [**Kubernetes Note App**](https://github.com/pramadani/Kubernetes-Note-App) is a note app in three services for a cloud computing course. Flask, PostgreSQL, and nginx.
- [**Microdot Note App**](https://github.com/pramadani/Microdot_Note_App) is a note app that runs on a Raspberry Pi Pico W. MicroPython and Vue.

<p align="center">
  <a href="https://pramadani.web.id"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/footer-dark.svg"><img src="assets/footer-light.svg" alt="Gradient waves that link to the Pramadani website" width="100%"></picture></a>
</p>
