package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/hypercore-one/go-zdk/utils"
	"github.com/hypercore-one/go-zdk/utils/template"
	"github.com/urfave/cli/v2"
	"github.com/zenon-network/go-zenon/common"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
)

var znnCliDIDCreateIdentity = &cli.Command{
	Name:  "did.createIdentity",
	Usage: "controllerAddress",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("did.createIdentity controllerAddress")
			return nil
		}

		kp, err := getZnnCliSigner(walletDir, cCtx)
		if err != nil {
			fmt.Println("Error getting signer:", err)
			return err
		}
		z, err := connect(url, chainId)
		if err != nil {
			fmt.Println("Error connecting to Zenon Network:", err)
			return err
		}

		controller, err := types.ParseAddress(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad controllerAddress:", err)
			return err
		}

		data, err := definition.ABIDid.PackMethod(
			definition.CreateIdentityMethodName,
			controller,
		)
		if err != nil {
			fmt.Println("Error packing CreateIdentity data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.DIDContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Creating DID identity with controller %v\n", controller)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending CreateIdentity tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliDIDAddVerificationMethod = &cli.Command{
	Name:  "did.addVerificationMethod",
	Usage: "methodId keyType publicKeyHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 3 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("did.addVerificationMethod methodId keyType publicKeyHex")
			return nil
		}

		kp, err := getZnnCliSigner(walletDir, cCtx)
		if err != nil {
			fmt.Println("Error getting signer:", err)
			return err
		}
		z, err := connect(url, chainId)
		if err != nil {
			fmt.Println("Error connecting to Zenon Network:", err)
			return err
		}

		methodId := cCtx.Args().Get(0)

		keyType, err := strconv.ParseUint(cCtx.Args().Get(1), 10, 8)
		if err != nil {
			fmt.Println("Error bad keyType:", err)
			return err
		}

		publicKey, err := hex.DecodeString(cCtx.Args().Get(2))
		if err != nil {
			fmt.Println("Error bad publicKeyHex:", err)
			return err
		}

		data, err := definition.ABIDid.PackMethod(
			definition.AddVerificationMethodMethodName,
			methodId,
			uint8(keyType),
			publicKey,
		)
		if err != nil {
			fmt.Println("Error packing AddVerificationMethod data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.DIDContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Adding verification method %v\n", methodId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending AddVerificationMethod tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliDIDRemoveVerificationMethod = &cli.Command{
	Name:  "did.removeVerificationMethod",
	Usage: "methodId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("did.removeVerificationMethod methodId")
			return nil
		}

		kp, err := getZnnCliSigner(walletDir, cCtx)
		if err != nil {
			fmt.Println("Error getting signer:", err)
			return err
		}
		z, err := connect(url, chainId)
		if err != nil {
			fmt.Println("Error connecting to Zenon Network:", err)
			return err
		}

		methodId := cCtx.Args().Get(0)

		data, err := definition.ABIDid.PackMethod(
			definition.RemoveVerificationMethodName,
			methodId,
		)
		if err != nil {
			fmt.Println("Error packing RemoveVerificationMethod data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.DIDContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Removing verification method %v\n", methodId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending RemoveVerificationMethod tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliDIDSetServiceEndpoint = &cli.Command{
	Name:  "did.setServiceEndpoint",
	Usage: "serviceId serviceType endpoint",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 3 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("did.setServiceEndpoint serviceId serviceType endpoint")
			return nil
		}

		kp, err := getZnnCliSigner(walletDir, cCtx)
		if err != nil {
			fmt.Println("Error getting signer:", err)
			return err
		}
		z, err := connect(url, chainId)
		if err != nil {
			fmt.Println("Error connecting to Zenon Network:", err)
			return err
		}

		serviceId := cCtx.Args().Get(0)
		serviceType := cCtx.Args().Get(1)
		endpoint := cCtx.Args().Get(2)

		data, err := definition.ABIDid.PackMethod(
			definition.SetServiceEndpointMethodName,
			serviceId,
			serviceType,
			endpoint,
		)
		if err != nil {
			fmt.Println("Error packing SetServiceEndpoint data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.DIDContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Setting service endpoint %v\n", serviceId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending SetServiceEndpoint tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliDIDResolveIdentity = &cli.Command{
	Name:  "did.resolveIdentity",
	Usage: "address",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("did.resolveIdentity address")
			return nil
		}

		kp, err := getZnnCliSigner(walletDir, cCtx)
		if err != nil {
			fmt.Println("Error getting signer:", err)
			return err
		}
		z, err := connect(url, chainId)
		if err != nil {
			fmt.Println("Error connecting to Zenon Network:", err)
			return err
		}

		addr, err := types.ParseAddress(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad address:", err)
			return err
		}

		data, err := definition.ABIDid.PackMethod(
			definition.ResolveIdentityMethodName,
			addr,
		)
		if err != nil {
			fmt.Println("Error packing ResolveIdentity data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.DIDContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Resolving DID identity for %v\n", addr)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending ResolveIdentity tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliDIDGetDocument = &cli.Command{
	Name:  "did.getDocument",
	Usage: "address",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("did.getDocument address")
			return nil
		}

		_, err := getZnnCliSigner(walletDir, cCtx)
		if err != nil {
			fmt.Println("Error getting signer:", err)
			return err
		}
		z, err := connect(url, chainId)
		if err != nil {
			fmt.Println("Error connecting to Zenon Network:", err)
			return err
		}

		addr, err := types.ParseAddress(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad address:", err)
			return err
		}

		var result definition.DIDDocument
		err = z.Call(&result, "embedded.did.getDocument", addr)
		if err != nil {
			fmt.Println("Error getting DID document:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling DID document:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliDIDGetVerificationMethod = &cli.Command{
	Name:  "did.getVerificationMethod",
	Usage: "ownerAddress methodId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 2 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("did.getVerificationMethod ownerAddress methodId")
			return nil
		}

		_, err := getZnnCliSigner(walletDir, cCtx)
		if err != nil {
			fmt.Println("Error getting signer:", err)
			return err
		}
		z, err := connect(url, chainId)
		if err != nil {
			fmt.Println("Error connecting to Zenon Network:", err)
			return err
		}

		owner, err := types.ParseAddress(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad ownerAddress:", err)
			return err
		}

		methodId := cCtx.Args().Get(1)

		var result definition.VerificationMethod
		err = z.Call(&result, "embedded.did.getVerificationMethod", owner, methodId)
		if err != nil {
			fmt.Println("Error getting verification method:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling verification method:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliDIDGetServiceEndpoint = &cli.Command{
	Name:  "did.getServiceEndpoint",
	Usage: "ownerAddress serviceId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 2 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("did.getServiceEndpoint ownerAddress serviceId")
			return nil
		}

		_, err := getZnnCliSigner(walletDir, cCtx)
		if err != nil {
			fmt.Println("Error getting signer:", err)
			return err
		}
		z, err := connect(url, chainId)
		if err != nil {
			fmt.Println("Error connecting to Zenon Network:", err)
			return err
		}

		owner, err := types.ParseAddress(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad ownerAddress:", err)
			return err
		}

		serviceId := cCtx.Args().Get(1)

		var result definition.ServiceEndpoint
		err = z.Call(&result, "embedded.did.getServiceEndpoint", owner, serviceId)
		if err != nil {
			fmt.Println("Error getting service endpoint:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling service endpoint:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}
