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

var znnCliGalvVerifyLineage = &cli.Command{
	Name:  "galv.verifyLineage",
	Usage: "genesisHash anchorType anchorRefHex frontierHash ancestryProofHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 5 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("galv.verifyLineage genesisHash anchorType anchorRefHex frontierHash ancestryProofHex")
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

		genesisHash := types.HexToHashPanic(cCtx.Args().Get(0))

		anchorType, err := strconv.ParseUint(cCtx.Args().Get(1), 10, 8)
		if err != nil {
			fmt.Println("Error bad anchorType:", err)
			return err
		}

		anchorRef, err := hex.DecodeString(cCtx.Args().Get(2))
		if err != nil {
			fmt.Println("Error bad anchorRefHex:", err)
			return err
		}

		frontierHash := types.HexToHashPanic(cCtx.Args().Get(3))

		ancestryProof, err := hex.DecodeString(cCtx.Args().Get(4))
		if err != nil {
			fmt.Println("Error bad ancestryProofHex:", err)
			return err
		}

		data, err := definition.ABIGalv.PackMethod(
			definition.VerifyLineageMethodName,
			genesisHash,
			uint8(anchorType),
			anchorRef,
			frontierHash,
			ancestryProof,
		)
		if err != nil {
			fmt.Println("Error packing VerifyLineage data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.GalvContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Verifying lineage from genesis %v to frontier %v\n", genesisHash, frontierHash)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending VerifyLineage tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliGalvGetVerificationResult = &cli.Command{
	Name:  "galv.getVerificationResult",
	Usage: "frontierHash",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("galv.getVerificationResult frontierHash")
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

		frontierHash := types.HexToHashPanic(cCtx.Args().Get(0))

		var result definition.VerificationResult
		err = z.Call(&result, "embedded.galv.getVerificationResult", frontierHash)
		if err != nil {
			fmt.Println("Error getting verification result:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling verification result:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}
