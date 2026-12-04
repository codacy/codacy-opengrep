use ed25519_dalek::SigningKey;
use openssl::pkey::PKey;
use openssl::rsa::Rsa;
use p256::ecdsa::SigningKey as P256SigningKey;
use rand::rngs::OsRng;
use ring::{agreement, rand::SystemRandom, signature};
use rsa::{Oaep, RsaPrivateKey, RsaPublicKey};
use sha2::Sha256;
use x25519_dalek::{EphemeralSecret, PublicKey};

fn rustcrypto_rsa(data: &[u8]) -> Vec<u8> {
    let mut rng = OsRng;
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let private_key = RsaPrivateKey::new(&mut rng, 4096).expect("key");
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let public_key = RsaPublicKey::from(&private_key);
    public_key.encrypt(&mut rng, Oaep::new::<Sha256>(), data).expect("encrypt")
}

fn dalek_and_p256() {
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let signing_key = SigningKey::generate(&mut OsRng);
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let p256_key = P256SigningKey::random(&mut OsRng);
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let secret = EphemeralSecret::random_from_rng(OsRng);
    let public = PublicKey::from(&secret);
    let _ = (signing_key, p256_key, public);
}

fn ring_keys() -> Result<(), ring::error::Unspecified> {
    let rng = SystemRandom::new();
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let pkcs8 = signature::Ed25519KeyPair::generate_pkcs8(&rng)?;
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let _key_pair = signature::Ed25519KeyPair::from_pkcs8(pkcs8.as_ref())?;
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let _private_key = agreement::EphemeralPrivateKey::generate(&agreement::X25519, &rng)?;
    Ok(())
}

fn rust_openssl() -> Result<(), openssl::error::ErrorStack> {
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let rsa = Rsa::generate(3072)?;
    // ruleid: codacy.rust.security.quantum-vulnerable-crypto
    let ed25519 = PKey::generate_ed25519()?;
    let pkey = PKey::from_rsa(rsa)?;
    let _ = (ed25519, pkey);
    Ok(())
}

fn post_quantum_and_symmetric() {
    // ok: codacy.rust.security.quantum-vulnerable-crypto
    let (decapsulation_key, encapsulation_key) = ml_kem::MlKem768::generate(&mut OsRng);
    // ok: codacy.rust.security.quantum-vulnerable-crypto
    let ml_dsa = ml_dsa::SigningKey::<ml_dsa::MlDsa65>::from_seed(&[0u8; 32].into());
    // ok: codacy.rust.security.quantum-vulnerable-crypto
    let aes_key = aes_gcm::Aes256Gcm::generate_key(&mut OsRng);
    let _ = (decapsulation_key, encapsulation_key, ml_dsa, aes_key);
}

fn main() {}
