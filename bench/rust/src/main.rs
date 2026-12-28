// As bench/speed.bx, with the crate totp-rs.
use std::hint::black_box;
use std::time::Instant;
use totp_rs::{Algorithm, Secret, TOTP};

const EACH: u64 = 20000;
const START: u64 = 1800000000;

fn best(name: &str, work: impl Fn() -> u64) {
    let (mut least, mut sum) = (u128::MAX, 0);
    for _ in 0..7 {
        let began = Instant::now();
        sum = black_box(work());
        least = least.min(began.elapsed().as_nanos());
    }
    println!("{name}\t{}\t{sum}", least / EACH as u128);
}

fn main() {
    let text = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP";
    let key = Secret::Encoded(text.into()).to_bytes().unwrap();
    for hash in [Algorithm::SHA1, Algorithm::SHA256, Algorithm::SHA512] {
        let totp = TOTP::new(hash, 6, 1, 30, key.clone(), None, "li".into()).unwrap();
        best(&format!("A code, {hash}"), || (0..EACH).map(|i| totp.generate(black_box(START + 30 * i)).as_bytes()[5] as u64).sum());
    }
    let totp = TOTP::new(Algorithm::SHA1, 6, 1, 30, key, None, "li".into()).unwrap();
    best("Checking a code", || (0..EACH).filter(|i| totp.check(black_box("123456"), START + 30 * i)).count() as u64);
    let link = format!("otpauth://totp/STM:li%40example.com?secret={text}&issuer=STM&algorithm=SHA256&digits=8&period=60");
    best("Reading a link", || (0..EACH).map(|_| TOTP::from_url(black_box(&link)).unwrap().digits as u64).sum());
}
