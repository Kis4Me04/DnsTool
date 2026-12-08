<img width="812" height="613" alt="Screenshot_20261208-165854" src="https://github.com/user-attachments/assets/9a8e72f5-338e-4cba-9777-30d9ea3f6220" />

**A simple interactive CLI utility written in Go.**

## ✨ Features

Interactive terminal menu with the following DNS lookup tools:

- **[1] Resolve Domain** — Resolve a domain name to its IP address(es) (A/AAAA records).
- **[2] Reverse Lookup** — Find the hostname associated with an IP address (PTR lookup).
- **[3] NameServers** — Retrieve the authoritative name servers (NS records) for a domain.
- **[4] MX Records** — Look up Mail Exchange (MX) records for a domain.

## 📦 Installation

### Linux

Download the binary, make it executable, and run:

```bash
wget https://github.com/Kis4Me04/DnsTool/releases/download/2.0.0/dnstool-linux-amd64
chmod +x ./dnstool-linux-amd64
./dnstool-linux-amd64
```

## 🛠️ Build

Make sure you have [Go](https://go.dev/dl/) installed, then clone the repository and build the binary:

```bash
git clone https://github.com/Kis4Me04/DnsTool.git
cd DnsTool
go build -o dnstool .
./dnstool
```
