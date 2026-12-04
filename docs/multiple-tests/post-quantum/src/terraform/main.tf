resource "tls_private_key" "ssh" {
  # ruleid: codacy.terraform.security.quantum-vulnerable-crypto
  algorithm = "RSA"
  rsa_bits  = 4096
}

resource "tls_private_key" "ingress" {
  # ruleid: codacy.terraform.security.quantum-vulnerable-crypto
  algorithm   = "ECDSA"
  ecdsa_curve = "P384"
}

resource "aws_kms_key" "signing" {
  description = "Release signing key"
  key_usage   = "SIGN_VERIFY"
  # ruleid: codacy.terraform.security.quantum-vulnerable-crypto
  customer_master_key_spec = "ECC_NIST_P256"
}

resource "aws_kms_key" "post_quantum_signing" {
  description = "Post-quantum release signing key"
  key_usage   = "SIGN_VERIFY"
  # ok: codacy.terraform.security.quantum-vulnerable-crypto
  customer_master_key_spec = "ML_DSA_65"
}

resource "aws_kms_key" "data" {
  description = "Data encryption key"
  # ok: codacy.terraform.security.quantum-vulnerable-crypto
  customer_master_key_spec = "SYMMETRIC_DEFAULT"
}

resource "google_kms_crypto_key" "asymmetric_decrypt" {
  name     = "asymmetric-decrypt"
  key_ring = google_kms_key_ring.keyring.id
  purpose  = "ASYMMETRIC_DECRYPT"

  version_template {
    # ruleid: codacy.terraform.security.quantum-vulnerable-crypto
    algorithm = "RSA_DECRYPT_OAEP_3072_SHA256"
  }
}

resource "google_kms_crypto_key" "symmetric" {
  name     = "symmetric"
  key_ring = google_kms_key_ring.keyring.id

  version_template {
    # ok: codacy.terraform.security.quantum-vulnerable-crypto
    algorithm = "GOOGLE_SYMMETRIC_ENCRYPTION"
  }
}

resource "azurerm_key_vault_key" "generated" {
  name         = "generated-certificate"
  key_vault_id = azurerm_key_vault.example.id
  # ruleid: codacy.terraform.security.quantum-vulnerable-crypto
  key_type = "RSA-HSM"
  key_size = 4096
  key_opts = ["decrypt", "encrypt", "sign", "unwrapKey", "verify", "wrapKey"]
}
