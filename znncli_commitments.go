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

var znnCliCommitmentsCreate = &cli.Command{
	Name:  "commitments.create",
	Usage: "commitType payloadHash",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 2 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitments.create commitType payloadHash")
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

		commitType, err := strconv.ParseUint(cCtx.Args().Get(0), 10, 8)
		if err != nil {
			fmt.Println("Error bad commitType:", err)
			return err
		}

		payloadHash := types.HexToHashPanic(cCtx.Args().Get(1))

		data, err := definition.ABICommitments.PackMethod(
			definition.CreateCommitmentMethodName,
			uint8(commitType),
			payloadHash,
		)
		if err != nil {
			fmt.Println("Error packing CreateCommitment data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.CommitmentsContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Creating commitment type=%d payloadHash=%v\n", commitType, payloadHash)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending CreateCommitment tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliCommitmentsReveal = &cli.Command{
	Name:  "commitments.reveal",
	Usage: "commitmentId preimageHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 2 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitments.reveal commitmentId preimageHex")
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

		commitmentId := types.HexToHashPanic(cCtx.Args().Get(0))

		preimage, err := hex.DecodeString(cCtx.Args().Get(1))
		if err != nil {
			fmt.Println("Error bad preimageHex:", err)
			return err
		}

		data, err := definition.ABICommitments.PackMethod(
			definition.RevealCommitmentMethodName,
			commitmentId,
			preimage,
		)
		if err != nil {
			fmt.Println("Error packing RevealCommitment data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.CommitmentsContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Revealing commitment %v\n", commitmentId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending RevealCommitment tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliCommitmentsGet = &cli.Command{
	Name:  "commitments.get",
	Usage: "commitmentId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitments.get commitmentId")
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

		commitmentId := types.HexToHashPanic(cCtx.Args().Get(0))

		var result definition.CommitmentInfo
		err = z.Call(&result, "embedded.commitments.getCommitment", commitmentId)
		if err != nil {
			fmt.Println("Error getting commitment:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling commitment:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}
