package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

var version = "dev"

func showMenu() {
	showbanner()
	fmt.Println("[1] - Resolve Domain")
	fmt.Println("[2] - Reverse Lookup")
	fmt.Println("[3] - NameServers")
	fmt.Println("[4] - MX Records")
	fmt.Println("[0] - Exit")
}

func main() {
	showMenu()
	in := bufio.NewScanner(os.Stdin)

	for {

		fmt.Print("Select Option: ")

		if !in.Scan() {
			if err := in.Err(); err != nil {
				fmt.Println("Error:", err)
			}
			return
		}

		switch strings.TrimSpace(in.Text()) {
		case "1":
			resolveDomain(in)
		case "2":
			reverseLookup(in)
		case "3":
			lookupNameServers(in)
		case "4":
			lookupMX(in)
		case "0", "exit", "Exit", "EXIT":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid Option:", in.Text())
		}
	}
}

func resolveDomain(in *bufio.Scanner) {
	fmt.Print("\nEnter a domain: ")
	if !in.Scan() {
		return
	}
	domain := strings.TrimSpace(in.Text())
	if domain == "" {
		fmt.Println("Error: input cannot be empty")
		return
	}

	ips, err := net.LookupIP(domain)
	if err != nil {
		fmt.Println("Error resolving domain", err)
		return
	}

	for i, ip := range ips {
		fmt.Printf("%d) IP for %s => %s\n", i+1, domain, ip)
	}
	fmt.Println()
}

func reverseLookup(in *bufio.Scanner) {
	fmt.Print("\nEnter IP: ")
	if !in.Scan() {
		return
	}
	ip := strings.TrimSpace(in.Text())
	if ip == "" {
		fmt.Println("Error: input cannot be empty")
		return
	}

	domains, err := net.LookupAddr(ip)
	if err != nil {
		fmt.Println("Reverse lookup failed:", err)
		return
	}

	for i, name := range domains {
		fmt.Printf("%d) Domain for %s => %s\n", i+1, ip, name)
	}
	fmt.Println()

}

func lookupNameServers(in *bufio.Scanner) {
	fmt.Print("\nEnter a domain: ")
	if !in.Scan() {
		return
	}
	domain := strings.TrimSpace(in.Text())
	if domain == "" {
		fmt.Println("Error: input cannot be empty")
		return
	}

	nsrecords, err := net.LookupNS(domain)
	if err != nil {
		fmt.Println("Error finding NS records:", err)
		return
	}

	for i, ns := range nsrecords {
		fmt.Printf("%d) NameServers for %s => %s\n", i+1, domain, ns.Host)
	}
	fmt.Println()
}

func lookupMX(in *bufio.Scanner) {
	fmt.Print("\nEnter a domain: ")
	if !in.Scan() {
		return
	}
	domain := strings.TrimSpace(in.Text())
	if domain == "" {
		fmt.Println("Error: input cannot be empty")
		return
	}

	mxrecords, err := net.LookupMX(domain)
	if err != nil {
		fmt.Println("Error finding MX records:", err)
		return
	}

	for i, mx := range mxrecords {
		fmt.Printf("%d) MX-Servers for %s => %s\n", i+1, domain, mx.Host)
	}
	fmt.Println()
}
