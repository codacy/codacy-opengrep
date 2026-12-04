using System.Security.Cryptography;
using System.Security.Cryptography.X509Certificates;
using Microsoft.IdentityModel.Tokens;

public class QuantumVulnerableCrypto
{
    public byte[] EncryptWithRsa(byte[] data)
    {
        // ruleid: codacy.csharp.security.quantum-vulnerable-crypto
        using var rsa = RSA.Create(4096);
        return rsa.Encrypt(data, RSAEncryptionPadding.OaepSHA256);
    }

    public byte[] SignWithEcdsa(byte[] data)
    {
        // ruleid: codacy.csharp.security.quantum-vulnerable-crypto
        using var ecdsa = ECDsa.Create(ECCurve.NamedCurves.nistP256);
        return ecdsa.SignData(data, HashAlgorithmName.SHA256);
    }

    public byte[] DeriveSharedSecret(ECDiffieHellmanPublicKey peer)
    {
        // ruleid: codacy.csharp.security.quantum-vulnerable-crypto
        using var ecdh = ECDiffieHellman.Create();
        return ecdh.DeriveKeyMaterial(peer);
    }

    public byte[] LegacyProviders(byte[] data)
    {
        // ruleid: codacy.csharp.security.quantum-vulnerable-crypto
        using var csp = new RSACryptoServiceProvider(2048);
        // ruleid: codacy.csharp.security.quantum-vulnerable-crypto
        using var cng = new ECDsaCng();
        return csp.SignData(data, HashAlgorithmName.SHA256, RSASignaturePadding.Pkcs1);
    }

    public bool VerifyWithCertificate(X509Certificate2 certificate, byte[] data, byte[] signature)
    {
        // ruleid: codacy.csharp.security.quantum-vulnerable-crypto
        using var publicKey = certificate.GetRSAPublicKey();
        return publicKey.VerifyData(data, signature, HashAlgorithmName.SHA256, RSASignaturePadding.Pss);
    }

    public SigningCredentials JwtSigningCredentials(RSA rsa)
    {
        // ruleid: codacy.csharp.security.quantum-vulnerable-crypto
        var key = new RsaSecurityKey(rsa);
        return new SigningCredentials(key, SecurityAlgorithms.RsaSha256);
    }

    public byte[] SymmetricAndPostQuantum(byte[] data)
    {
        // ok: codacy.csharp.security.quantum-vulnerable-crypto
        using var aes = Aes.Create();
        // ok: codacy.csharp.security.quantum-vulnerable-crypto
        using var mlKem = MLKem.GenerateKey(MLKemAlgorithm.MLKem768);
        // ok: codacy.csharp.security.quantum-vulnerable-crypto
        using var hmac = new HMACSHA256(aes.Key);
        // ok: codacy.csharp.security.quantum-vulnerable-crypto
        return SHA256.HashData(hmac.ComputeHash(data));
    }
}
