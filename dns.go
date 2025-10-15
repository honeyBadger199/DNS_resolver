package main

import (
	"fmt"

	"github.com/miekg/dns"
)


func resolveDNSServer(name string)([]dns.RR,error){
nameServer := "8.8.8.8"
	c:= new(dns.Client)
for{
	
	m:= new(dns.Msg)
	fmt.Printf("A query has been sent to resolve about %s\n",name)
	m.SetQuestion(dns.Fqdn(name),dns.TypeA)
	response,_,err:= c.Exchange(m,fmt.Sprintf("%s:53",nameServer))
	if err!=nil{
		return nil,err
	}

	if len(response.Answer) > 0 {
			if cname, ok := response.Answer[0].(*dns.CNAME); ok {
				return resolveDNSServer(cname.Target)
			}
			return response.Answer, nil
	}
	if len(response.Ns)>0{

			var nextNameserver string
			var nsRecord *dns.NS
			for _, rr := range response.Ns {
				if ns, ok := rr.(*dns.NS); ok {
					nsRecord = ns
					break
				}	
			}
			if(nsRecord!=nil){
				for _,answer:= range response.Extra{
				if a,ok:= answer.(*dns.A);ok && a.Header().Name == nsRecord.Ns{
				nextNameserver = a.A.String()
			break
				}
			}
				if(nextNameserver!=""){
					nameServer = nextNameserver 
					continue
				}else{
					nsIP, err := resolveDNSServer(nsRecord.Ns)
					if(err!=nil){
						return nil, fmt.Errorf("failed to resolve nameserver: %s", nsRecord.Ns)
					}
				if len(nsIP) > 0 {
						if a, ok := nsIP[0].(*dns.A); ok {
							nameServer = a.A.String()
							continue
						}
					}
				}
			}
	}
		return nil, fmt.Errorf("resolution failed for %s", name)
	}	

}

/*

func resolveDNSServer(name string) ([]dns.RR, error) {
	nameserver := "8.8.8.8"
	c := new(dns.Client)

	for {
		m := new(dns.Msg)
		m.SetQuestion(dns.Fqdn(name), dns.TypeA)
		fmt.Printf("Querying %s about %s\n", nameserver, name)

		resp, _, err := c.Exchange(m, fmt.Sprintf("%s:53", nameserver))
		if err != nil {
			return nil, err
		}

		if len(resp.Answer) > 0 {
			// Answer found
			if cname, ok := resp.Answer[0].(*dns.CNAME); ok {
				return resolveDNSServer(cname.Target)
			}
			return resp.Answer, nil
		}

		if len(resp.Ns) > 0 {
			// Authority section, find the next nameserver
			var nextNameserver string
			var nsRecord *dns.NS

			// Find NS record
			for _, rr := range resp.Ns {
				if ns, ok := rr.(*dns.NS); ok {
					nsRecord = ns
					break
				}
			}

			if nsRecord != nil {
				// Find A record for the nameserver in the Extra section
				for _, rr := range resp.Extra {
					if a, ok := rr.(*dns.A); ok && a.Header().Name == nsRecord.Ns {
						nextNameserver = a.A.String()
						break
					}
				}

				if nextNameserver != "" {
					nameserver = nextNameserver
					continue // continue to next iteration of the loop
				} else {
					// If no A record in Extra, resolve the NS domain
					nsIP, err := resolveDNSServer(nsRecord.Ns)
					if err != nil {
						return nil, fmt.Errorf("failed to resolve nameserver: %s", nsRecord.Ns)
					}
					if len(nsIP) > 0 {
						if a, ok := nsIP[0].(*dns.A); ok {
							nameserver = a.A.String()
							continue // continue to next iteration of the loop
						}
					}
				}
			}
		}

		return nil, fmt.Errorf("resolution failed for %s", name)
	}
}
*/