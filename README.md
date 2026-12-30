<p>
  <a href="https://pramadani.web.id">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="header-dark.svg">
      <img src="header-light.svg" alt="Ararya Pramadani. Five projects on one small server: Web Tunnel, Flare Tunnel, One Port, Karali, and Tw Builder." width="640">
    </picture>
  </a>
</p>

I'm a management trainee at PT Pindad and a Brawijaya University graduate. After work I build tools that connect devices, chats, and documents, mostly in Go. I like taking networking and software systems apart until I can build my own.

[pramadani.web.id](https://pramadani.web.id) · [LinkedIn](https://www.linkedin.com/in/pramadani)

### [Web Tunnel](https://web-tunnel.pramadani.web.id)

Play on a friend's game server when neither of you has a public IP. It connects the two devices directly when the network allows it and goes through a relay when it doesn't. Traffic is encrypted between the devices, so the relay can't read it. Sharing needs a relay server, which you can run yourself.

Go, Wails, React, KCP, TLS 1.3. Runs on Windows, Linux, and Android.

### [Flare Tunnel](https://flare-tunnel.pramadani.web.id)

Open a website, database, or SSH server on your own machine to the internet without touching the router. Websites open in any browser. Everything else opens in the client app with a connection code. Sharing needs a domain on Cloudflare.

Go, Wails, React, Cloudflare Tunnel. Runs on Windows, Linux, and Android.

### [One Port](https://one-port.pramadani.web.id)

Some VPS plans give you very few public ports. One Port recognizes SSH, HTTPS, HTTP, and plain TCP on a single port and sends each to the right service. If you move SSH behind it, the installer undoes the change after 120 seconds unless you confirm you can still log in.

Go, React. Runs on Linux or in Docker.

### [Karali](https://karali.pramadani.web.id)

Send a video on WhatsApp and get back a sticker, GIF, or voice note. It also merges, splits, and compresses PDFs. The website does the same things if you'd rather click than type commands.

Go, React, PostgreSQL, ffmpeg.

### [Tw Builder](https://tw-builder.pramadani.web.id)

Write a quarterly exam report for PT Pindad in Markdown and export it as PDF and DOCX. The cover, table of contents, figure numbers, and bibliography are filled in for you. Anyone can look at the site, but using it needs an approved account.

Go, React, TypeScript. The server doesn't need LibreOffice or Chromium.

---

The code for these five is private. Their sites are public, in Indonesian, and share one server with 1 core and 2 GB of RAM.

Older public code: [a camera-based people counter](https://github.com/pramadani/IoT_Person_Counter) from my 2024 internship at BBPPMPV BOE Malang, and [a note app that runs on a Raspberry Pi Pico W](https://github.com/pramadani/Microdot_Note_App).
