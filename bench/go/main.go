// As bench/speed.bx, with github.com/pquerna/otp.
package main

import (
	"fmt"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const each, start = 20000, 1800000000

func best(name string, work func() int) {
	least, sum := int64(1)<<60, 0
	for round := 0; round < 7; round++ {
		began := time.Now()
		sum = work()
		least = min(least, time.Since(began).Nanoseconds())
	}
	fmt.Printf("%s\t%d\t%d\n", name, least/each, sum)
}

func main() {
	text := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	for _, hash := range []otp.Algorithm{otp.AlgorithmSHA1, otp.AlgorithmSHA256, otp.AlgorithmSHA512} {
		opts := totp.ValidateOpts{Period: 30, Digits: 6, Algorithm: hash}
		best("A code, "+hash.String(), func() int {
			sum := 0
			for i := int64(0); i < each; i++ {
				code, _ := totp.GenerateCodeCustom(text, time.Unix(start+30*i, 0), opts)
				sum += int(code[5])
			}
			return sum
		})
	}
	best("Checking a code", func() int {
		sum := 0
		for i := int64(0); i < each; i++ {
			if ok, _ := totp.ValidateCustom("123456", text, time.Unix(start+30*i, 0), totp.ValidateOpts{Period: 30, Skew: 1, Digits: 6}); ok {
				sum++
			}
		}
		return sum
	})
	link := "otpauth://totp/STM:li%40example.com?secret=" + text + "&issuer=STM&algorithm=SHA256&digits=8&period=60"
	best("Reading a link", func() int {
		sum := 0
		for i := 0; i < each; i++ {
			if key, err := otp.NewKeyFromURL(link); err == nil && key.Secret() != "" && key.Issuer() != "" && key.Algorithm() == otp.AlgorithmSHA256 && key.Period() == 60 {
				sum += int(key.Digits())
			}
		}
		return sum
	})
}
