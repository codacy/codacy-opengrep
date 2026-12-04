<?php

use phpseclib3\Crypt\EC;
use phpseclib3\Crypt\RSA;

class QuantumVulnerableCrypto
{
    public function opensslKeys(string $data): array
    {
        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        $rsaKey = openssl_pkey_new(['private_key_bits' => 4096, 'private_key_type' => OPENSSL_KEYTYPE_RSA]);
        $details = openssl_pkey_get_details($rsaKey);

        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        openssl_public_encrypt($data, $encrypted, $details['key'], OPENSSL_PKCS1_OAEP_PADDING);

        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        openssl_sign($data, $signature, $rsaKey, OPENSSL_ALGO_SHA256);

        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        $ecKey = openssl_pkey_new(['private_key_type' => OPENSSL_KEYTYPE_EC, 'curve_name' => 'prime256v1']);

        return [$encrypted, $signature, $ecKey];
    }

    public function sodium(string $message): string
    {
        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        $keyPair = sodium_crypto_sign_keypair();
        $secretKey = sodium_crypto_sign_secretkey($keyPair);

        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        $signature = sodium_crypto_sign_detached($message, $secretKey);

        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        $boxKeyPair = sodium_crypto_box_keypair();

        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        return sodium_crypto_box_seal($message . $signature, sodium_crypto_box_publickey($boxKeyPair));
    }

    public function phpseclib(): array
    {
        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        $rsa = RSA::createKey(3072);
        // ruleid: codacy.php.security.quantum-vulnerable-crypto
        $ec = EC::createKey('Ed25519');
        return [$rsa, $ec];
    }

    public function symmetric(string $data): string
    {
        $key = random_bytes(SODIUM_CRYPTO_AEAD_XCHACHA20POLY1305_IETF_KEYBYTES);
        $nonce = random_bytes(SODIUM_CRYPTO_AEAD_XCHACHA20POLY1305_IETF_NPUBBYTES);
        // ok: codacy.php.security.quantum-vulnerable-crypto
        $sealed = sodium_crypto_aead_xchacha20poly1305_ietf_encrypt($data, '', $nonce, $key);
        // ok: codacy.php.security.quantum-vulnerable-crypto
        $secretBox = sodium_crypto_secretbox($data, random_bytes(24), random_bytes(32));
        // ok: codacy.php.security.quantum-vulnerable-crypto
        $aes = openssl_encrypt($data, 'aes-256-gcm', $key, 0, random_bytes(12), $tag);
        // ok: codacy.php.security.quantum-vulnerable-crypto
        return hash('sha3-256', $sealed . $secretBox . $aes);
    }
}
