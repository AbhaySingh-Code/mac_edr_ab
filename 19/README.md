# Swift Endpoint Security (ESF) Agent

A lightweight, native macOS process-auditing agent built in Swift using Apple's **Endpoint Security Framework** (`EndpointSecurity.framework`). The agent hooks into macOS kernel-level events to monitor process execution in real time.

---

## 🛠️ Prerequisites & Requirements

* **Operating System:** macOS 12.0 (Monterey) or later
* **Architecture:** ARM64 (Apple Silicon) or x86_64 (Intel)
* **Toolchain:** Swift 5.x+, Xcode Command Line Tools (`xcrun`, `swiftc`, `codesign`)
* **Privileges:** `root` (`sudo`) for execution
* **System Policy:** Development requires `com.apple.developer.endpoint-security.client` entitlement or local SIP policy override (`csrutil enable --custom-allow-executable-policy-override`).

---

## 📂 Project Structure

```text
.
├── main.swift          # Core Swift agent source code
├── entitlements.plist  # Required ESF entitlement definition
└── README.md           # Documentation