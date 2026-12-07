#include <memory>
#include <openssl/ec.h>
#include <openssl/ecdsa.h>
#include <openssl/evp.h>
#include <openssl/obj_mac.h>

class EcdsaSigner {
public:
    EcdsaSigner()
        // ruleid: codacy.c.security.quantum-vulnerable-crypto
        : key_(EC_KEY_new_by_curve_name(NID_X9_62_prime256v1), EC_KEY_free)
    {
        // ruleid: codacy.c.security.quantum-vulnerable-crypto
        EC_KEY_generate_key(key_.get());
    }

    ECDSA_SIG *sign(const unsigned char *digest, int length)
    {
        // ruleid: codacy.c.security.quantum-vulnerable-crypto
        return ECDSA_do_sign(digest, length, key_.get());
    }

private:
    std::unique_ptr<EC_KEY, decltype(&EC_KEY_free)> key_;
};

EVP_PKEY *makeEd25519Key()
{
    EVP_PKEY *pkey = nullptr;
    // ruleid: codacy.c.security.quantum-vulnerable-crypto
    EVP_PKEY_CTX *ctx = EVP_PKEY_CTX_new_id(EVP_PKEY_ED25519, nullptr);
    EVP_PKEY_keygen_init(ctx);
    EVP_PKEY_keygen(ctx, &pkey);
    EVP_PKEY_CTX_free(ctx);
    return pkey;
}

EVP_PKEY *makeMlDsaKey()
{
    // ok: codacy.c.security.quantum-vulnerable-crypto
    return EVP_PKEY_Q_keygen(nullptr, nullptr, "ML-DSA-87");
}
