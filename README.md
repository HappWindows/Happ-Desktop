# happ

Cross-platform **Happ Proxy Utility (`v4.8.17`)** companion toolkit aligned with **`Happ-proxy/happ-desktop`** (Windows x64/ARM64, macOS, Linux, iOS, and Android). Powered by the **Xray** engine with full support for **VLESS XTLS-Vision / Reality**, **VMess**, **Trojan**, **Shadowsocks AEAD-2022**, and **Hysteria2**, plus encrypted auto-updating subscriptions, parallel latency checks, GeoIP/GeoSite routing rules, and TUN mode.

<p align="center">
  
<img width="700" height="367" alt="image" src="https://github.com/user-attachments/assets/77a2d0b0-7469-4975-905c-9345cbafaaf1" />

<img width="546" height="366" alt="image" src="https://github.com/user-attachments/assets/e2eb992b-de8b-46ef-9bf8-e55cddad2963" />

## Xray Multi-Protocol Core and Encrypted Subscriptions
- **URI & subscription validator**: parses `vless://`, `vmess://`, `trojan://`, `ss://`, and `hysteria2://` share links with transport/security checks inside [`uri.go`](files/internal/sub/uri.go).
- **Split-tunnel routing profiles**: evaluates GeoIP private ranges, ad-block GeoSite sets, and default proxy outbounds in [`rules.go`](files/internal/routing/rules.go).

<p align="center">
<img width="1002" height="670" alt="image" src="https://github.com/user-attachments/assets/8aaf44c4-65a3-4028-acab-bd24c861451b" />


## Go Companion CLI for URI Parsing and Split Routing
1. Validate Happ subscription URIs and routing rules locally with [`main.go`](files/cmd/happ-ctl/main.go).
2. Run diagnostics via `go run ./cmd/happ-ctl -uri "vless://uuid@de.example.com:443?security=reality"`.

<img width="240" height="240" alt="image" src="https://github.com/user-attachments/assets/e1642e61-e8a2-41ae-889d-8c390068dbb0" />
