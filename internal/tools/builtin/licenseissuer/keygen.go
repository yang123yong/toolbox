// Package licenseissuer keygen.go: 本机机器码获取、官方内置密钥对读取与全新Ed25519密钥对生成处理
package licenseissuer

import (
	"toolbox/internal/license"
)

func handleGetCurMachine() (any, error) {
	return map[string]string{
		"machineId": license.GetMachineID(),
	}, nil
}

func handleGetBuiltinKey() (any, error) {
	return map[string]string{
		"publicKey":  license.BuiltinPublicKeyBase64,
		"privateKey": license.BuiltinPrivateKeyBase64,
		"machineId":  license.GetMachineID(),
	}, nil
}

func handleKeygen() (any, error) {
	pub, priv, err := license.GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	return KeygenResult{
		PublicKey:  pub,
		PrivateKey: priv,
	}, nil
}
