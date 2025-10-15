# DNS Resolver

A simple DNS resolver written in Go.

## Description

This program resolves a given domain name by querying DNS servers, starting from the root servers, until it finds the A records for the domain.

## Installation

To build the program, run the following command:

```bash
make build
```

## Usage

To run the program, use the following command:

```bash
go run main.go dns.go <domain-name>
```

Alternatively, you can use the Makefile:

```bash
make run ARGS=<domain-name>
```

## Example

```bash
make run ARGS=google.com
```
[Building and scaling Dns Resolver Infinitely] (https://www.youtube.com/watch?v=g_gKI2HCElk&t=1s)
[Building DNS resolver in golang] (https://timothya.com/blog/dns/)
Useful Links:-
