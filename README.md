# Position Size Calculator

A small Go desktop app for calculating trade position size from account risk.

## Features

- Account balance and risk percent inputs
- Entry, stop, and optional target price inputs
- Fee and leverage estimates
- Position units, notional value, margin, potential profit, and reward/risk output

## Run

```sh
go run .
```

## Test

```sh
go test ./...
```

## Build

```sh
go build -o position-size-calculator .
```
