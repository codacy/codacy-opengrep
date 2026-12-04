#include <openssl/bn.h>
#include <openssl/evp.h>
#include <openssl/pem.h>
#include <openssl/rsa.h>
#include <sodium.h>
#include <stdio.h>

EVP_PKEY *generate_rsa_evp(void)
{
    EVP_PKEY *pkey = NULL;
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    EVP_PKEY_CTX *ctx = EVP_PKEY_CTX_new_id(EVP_PKEY_RSA, NULL);
    EVP_PKEY_keygen_init(ctx);
    EVP_PKEY_CTX_set_rsa_keygen_bits(ctx, 4096);
    EVP_PKEY_keygen(ctx, &pkey);
    EVP_PKEY_CTX_free(ctx);
    return pkey;
}

EVP_PKEY *generate_x25519_evp(void)
{
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    return EVP_PKEY_Q_keygen(NULL, NULL, "X25519");
}

EVP_PKEY *generate_ec_by_name(void)
{
    EVP_PKEY *pkey = NULL;
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    EVP_PKEY_CTX *ctx = EVP_PKEY_CTX_new_from_name(NULL, "EC", NULL);
    EVP_PKEY_keygen_init(ctx);
    EVP_PKEY_generate(ctx, &pkey);
    EVP_PKEY_CTX_free(ctx);
    return pkey;
}

int legacy_rsa(RSA *rsa, BIGNUM *e, const unsigned char *in, unsigned char *out)
{
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    RSA_generate_key_ex(rsa, 2048, e, NULL);
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    return RSA_public_encrypt(32, in, out, rsa, RSA_PKCS1_OAEP_PADDING);
}

RSA *load_rsa(FILE *fp)
{
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    return PEM_read_RSAPrivateKey(fp, NULL, NULL, NULL);
}

void libsodium(void)
{
    unsigned char pk[crypto_sign_PUBLICKEYBYTES];
    unsigned char sk[crypto_sign_SECRETKEYBYTES];
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    crypto_sign_keypair(pk, sk);

    unsigned char box_pk[crypto_box_PUBLICKEYBYTES];
    unsigned char box_sk[crypto_box_SECRETKEYBYTES];
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    crypto_box_keypair(box_pk, box_sk);
}

EVP_PKEY *post_quantum_and_symmetric(unsigned char *key, unsigned char *iv)
{
    // ok: codacy.c.security.quantum-vulnerable-crypto
    EVP_PKEY *ml_kem = EVP_PKEY_Q_keygen(NULL, NULL, "ML-KEM-768");
    // ok: codacy.c.security.quantum-vulnerable-crypto
    EVP_PKEY_CTX *ml_dsa = EVP_PKEY_CTX_new_from_name(NULL, "ML-DSA-65", NULL);
    // ok: codacy.c.security.quantum-vulnerable-crypto
    EVP_CIPHER_CTX *aes = EVP_CIPHER_CTX_new();
    // ok: codacy.c.security.quantum-vulnerable-crypto
    EVP_EncryptInit_ex(aes, EVP_aes_256_gcm(), NULL, key, iv);
    EVP_PKEY_CTX_free(ml_dsa);
    EVP_CIPHER_CTX_free(aes);
    return ml_kem;
}
