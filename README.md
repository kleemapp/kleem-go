# kleem-go

The Go implementation of the Kleem protocol — encrypted peer-to-peer messaging and a self-custodial wallet backend.

kleem-go powers the [Kleem](https://kleem.app) desktop and mobile clients. It handles the messaging layer, account management, and wallet functionality.

## Features

- End-to-end encrypted 1:1 and group messaging
- Decentralized peer-to-peer message routing
- Self-custodial multi-chain wallet
- No phone number, no email, no central servers

## Building

kleem-go is built as a shared library and consumed by the Kleem clients.

```bash
make statusgo-shared-library
```

## License

Mozilla Public License 2.0. See [LICENSE.md](./LICENSE.md).
