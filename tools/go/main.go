// Codes and links as github.com/pquerna/otp makes them, for random secrets,
// one line of JSON each.
package main

import (
	"encoding/base32"
	"encoding/json"
	"math/rand"
	"os"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"
)

type Case struct {
	Kind    string `json:"kind"`
	Secret  string `json:"secret"`
	Hash    string `json:"hash"`
	Digits  int    `json:"digits"`
	Steam   bool   `json:"steam"`
	Period  int    `json:"period"`
	At      int64  `json:"at"` // Unix seconds, or the counter
	Code    string `json:"code"`
	Issuer  string `json:"issuer"`
	Account string `json:"account"`
	Link    string `json:"link"`
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func main() {
	random := rand.New(rand.NewSource(20270101))
	hashes := []otp.Algorithm{otp.AlgorithmSHA1, otp.AlgorithmSHA256, otp.AlgorithmSHA512}
	// None with a "&": this package writes it as it is, which cuts the link.
	issuers := []string{"Café Olympico", "Dépanneur du Coin", "B = C?", "STM"}
	accounts := []string{"marie@example.com", "jean tremblay", "li+test@example.com", "50%/50#"}
	out := json.NewEncoder(os.Stdout)
	for i := 0; i < 2000; i++ {
		key := make([]byte, 10+random.Intn(55))
		random.Read(key)
		secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(key)
		hash := hashes[random.Intn(3)]
		digits := 6 + random.Intn(3)
		c := Case{Secret: secret, Hash: hash.String(), Digits: digits, Period: []int{30, 60, 15, 90}[random.Intn(4)]}
		c.Issuer, c.Account = issuers[random.Intn(4)], accounts[random.Intn(4)]
		encoder := otp.EncoderDefault
		if i%10 == 0 {
			c.Steam, c.Digits, encoder = true, 5, otp.EncoderSteam
		}
		if i%3 == 0 {
			c.Kind, c.At, c.Period = "hotp", random.Int63n(1<<uint(1+random.Intn(60))), 30
			c.Code = must(hotp.GenerateCodeCustom(secret, uint64(c.At), hotp.ValidateOpts{Digits: otp.Digits(c.Digits), Algorithm: hash, Encoder: encoder}))
			c.Link = must(hotp.Generate(hotp.GenerateOpts{Issuer: c.Issuer, AccountName: c.Account, Secret: key, Digits: otp.Digits(c.Digits), Algorithm: hash})).URL()
		} else {
			c.Kind, c.At = "totp", random.Int63n(1<<33)
			c.Code = must(totp.GenerateCodeCustom(secret, time.Unix(c.At, 0), totp.ValidateOpts{Period: uint(c.Period), Digits: otp.Digits(c.Digits), Algorithm: hash, Encoder: encoder}))
			c.Link = must(totp.Generate(totp.GenerateOpts{Issuer: c.Issuer, AccountName: c.Account, Secret: key, Period: uint(c.Period), Digits: otp.Digits(c.Digits), Algorithm: hash})).URL()
		}
		if c.Steam {
			c.Link += "&encoder=steam"
		}
		out.Encode(c)
	}
}
