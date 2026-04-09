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

var znnCliSpvSubmitHeaders = &cli.Command{
	Name:  "spv.submitHeaders",
	Usage: "headerDataHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("spv.submitHeaders headerDataHex")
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

		headers, err := hex.DecodeString(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad headerDataHex:", err)
			return err
		}

		data, err := definition.ABIBitcoinSpv.PackMethod(
			definition.SubmitHeadersMethodName,
			headers,
		)
		if err != nil {
			fmt.Println("Error packing SubmitHeaders data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.BitcoinSpvContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Submitting %d bytes of Bitcoin headers\n", len(headers))
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending SubmitHeaders tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliSpvGetState = &cli.Command{
	Name:  "spv.getState",
	Usage: "",
	Action: func(cCtx *cli.Context) error {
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

		var result definition.SpvState
		err = z.Call(&result, "embedded.bitcoinSpv.getState")
		if err != nil {
			fmt.Println("Error getting SPV state:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling SPV state:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliSpvGetHeader = &cli.Command{
	Name:  "spv.getHeader",
	Usage: "height",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("spv.getHeader height")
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

		height, err := strconv.ParseUint(cCtx.Args().Get(0), 10, 64)
		if err != nil {
			fmt.Println("Error bad height:", err)
			return err
		}

		var result definition.BlockHeaderInfo
		err = z.Call(&result, "embedded.bitcoinSpv.getHeaderByHeight", height)
		if err != nil {
			fmt.Println("Error getting header:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling header info:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliSpvVerifyTx = &cli.Command{
	Name:  "spv.verifyTx",
	Usage: "txHashHex blockHeight merkleProofHex txIndex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 4 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("spv.verifyTx txHashHex blockHeight merkleProofHex txIndex")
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

		txHash, err := hex.DecodeString(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad txHashHex:", err)
			return err
		}

		blockHeight, err := strconv.ParseUint(cCtx.Args().Get(1), 10, 64)
		if err != nil {
			fmt.Println("Error bad blockHeight:", err)
			return err
		}

		merkleProof, err := hex.DecodeString(cCtx.Args().Get(2))
		if err != nil {
			fmt.Println("Error bad merkleProofHex:", err)
			return err
		}

		txIndex, err := strconv.ParseUint(cCtx.Args().Get(3), 10, 32)
		if err != nil {
			fmt.Println("Error bad txIndex:", err)
			return err
		}

		data, err := definition.ABIBitcoinSpv.PackMethod(
			definition.VerifyTransactionMethodName,
			txHash,
			blockHeight,
			merkleProof,
			uint32(txIndex),
		)
		if err != nil {
			fmt.Println("Error packing VerifyTransaction data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.BitcoinSpvContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Verifying Bitcoin tx %v at block height %d index %d\n",
			cCtx.Args().Get(0), blockHeight, txIndex)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending VerifyTransaction tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}
