require 'openssl'
require 'ed25519'
require 'rbnacl'

class QuantumVulnerableCrypto
  def rsa_key
    # ruleid: codacy.ruby.security.quantum-vulnerable-crypto
    OpenSSL::PKey::RSA.new(4096)
  end

  def load_rsa_key(pem)
    # ruleid: codacy.ruby.security.quantum-vulnerable-crypto
    OpenSSL::PKey::RSA.new(File.read(pem))
  end

  def ec_key
    # ruleid: codacy.ruby.security.quantum-vulnerable-crypto
    OpenSSL::PKey::EC.generate('prime256v1')
  end

  def ed25519_key
    # ruleid: codacy.ruby.security.quantum-vulnerable-crypto
    OpenSSL::PKey.generate_key('ED25519')
  end

  def dh_parameters
    # ruleid: codacy.ruby.security.quantum-vulnerable-crypto
    OpenSSL::PKey.generate_parameters('DH', 'dh_paramgen_prime_len' => 2048)
  end

  def ed25519_gem
    # ruleid: codacy.ruby.security.quantum-vulnerable-crypto
    Ed25519::SigningKey.generate
  end

  def rbnacl_box(their_public_key)
    # ruleid: codacy.ruby.security.quantum-vulnerable-crypto
    my_private_key = RbNaCl::PrivateKey.generate
    # ruleid: codacy.ruby.security.quantum-vulnerable-crypto
    RbNaCl::Box.new(their_public_key, my_private_key)
  end

  def post_quantum_and_symmetric(data)
    # ok: codacy.ruby.security.quantum-vulnerable-crypto
    ml_dsa = OpenSSL::PKey.generate_key('ML-DSA-65')
    # ok: codacy.ruby.security.quantum-vulnerable-crypto
    cipher = OpenSSL::Cipher.new('aes-256-gcm')
    # ok: codacy.ruby.security.quantum-vulnerable-crypto
    digest = OpenSSL::Digest::SHA256.hexdigest(data)
    [ml_dsa, cipher, digest]
  end
end
