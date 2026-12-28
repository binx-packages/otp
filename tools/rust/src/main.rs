// Codes and links as the crate totp-rs makes them, for random secrets, one
// line of JSON each.
use totp_rs::{Algorithm, TOTP};

struct Random(u64);

impl Random {
    fn below(&mut self, n: u64) -> u64 {
        self.0 ^= self.0 << 13;
        self.0 ^= self.0 >> 7;
        self.0 ^= self.0 << 17;
        self.0 % n
    }
}

fn main() {
    let mut random = Random(20270101);
    let issuers = ["Café Olympico", "Dépanneur du Coin", "A&B = C?", "STM"];
    let accounts = ["marie@example.com", "jean tremblay", "li+test@example.com", "50%/50#"];
    for i in 0..2000 {
        let key: Vec<u8> = (0..16 + random.below(49)).map(|_| random.below(256) as u8).collect();
        let steam = i % 10 == 0;
        let (hash, name) = match (steam, random.below(3)) {
            (true, _) => (Algorithm::Steam, "SHA1"),
            (_, 0) => (Algorithm::SHA1, "SHA1"),
            (_, 1) => (Algorithm::SHA256, "SHA256"),
            _ => (Algorithm::SHA512, "SHA512"),
        };
        let digits = if steam { 5 } else { 6 + random.below(3) as usize };
        let period = if steam { 30 } else { [30, 60, 15, 90][random.below(4) as usize] };
        let (issuer, account) = (issuers[random.below(4) as usize], accounts[random.below(4) as usize]);
        let totp = TOTP::new_unchecked(hash, digits, 1, period, key, Some(issuer.to_string()), account.to_string());
        let at = random.below(1 << 33);
        println!(
            "{{\"kind\":\"totp\",\"secret\":\"{}\",\"hash\":\"{name}\",\"digits\":{digits},\"steam\":{steam},\"period\":{period},\"at\":{at},\"code\":\"{}\",\"issuer\":\"{issuer}\",\"account\":\"{account}\",\"link\":\"{}\"}}",
            totp.get_secret_base32(), totp.generate(at), totp.get_url()
        );
    }
}
