package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"

	"github.com/hypercore-one/go-zdk/utils"
	"github.com/hypercore-one/go-zdk/utils/template"
	"github.com/urfave/cli/v2"
	"github.com/zenon-network/go-zenon/common"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
)

var znnCliPortalGetEbtcInfo = &cli.Command{
	Name:  "portal.getEbtcInfo",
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

		var result definition.PortalState
		err = z.Call(&result, "embedded.portal.getEbtcInfo")
		if err != nil {
			fmt.Println("Error getting eBTC info:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling eBTC info:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliPortalGetEbtcBalance = &cli.Command{
	Name:  "portal.getEbtcBalance",
	Usage: "address",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.getEbtcBalance address")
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

		var result big.Int
		err = z.Call(&result, "embedded.portal.getEbtcBalance", addr)
		if err != nil {
			fmt.Println("Error getting eBTC balance:", err)
			return err
		}

		fmt.Printf("eBTC balance for %s: %s\n", addr, result.String())
		return nil
	},
}

var znnCliPortalGetDeposit = &cli.Command{
	Name:  "portal.getDeposit",
	Usage: "btcTxHashHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.getDeposit btcTxHashHex")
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

		btcTxHash, err := hex.DecodeString(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad btcTxHashHex:", err)
			return err
		}

		var result definition.DepositRecord
		err = z.Call(&result, "embedded.portal.getDepositRecord", btcTxHash)
		if err != nil {
			fmt.Println("Error getting deposit record:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling deposit record:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliPortalRegisterDeposit = &cli.Command{
	Name:  "portal.registerDeposit",
	Usage: "btcTxHashHex blockHeaderHex merkleProofHex txIndex depositorAddress amount",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 6 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.registerDeposit btcTxHashHex blockHeaderHex merkleProofHex txIndex depositorAddress amount")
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

		btcTxHash, err := hex.DecodeString(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad btcTxHashHex:", err)
			return err
		}

		blockHeader, err := hex.DecodeString(cCtx.Args().Get(1))
		if err != nil {
			fmt.Println("Error bad blockHeaderHex:", err)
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

		depositorAddr, err := types.ParseAddress(cCtx.Args().Get(4))
		if err != nil {
			fmt.Println("Error bad depositorAddress:", err)
			return err
		}

		amount, ok := new(big.Int).SetString(cCtx.Args().Get(5), 10)
		if !ok {
			fmt.Println("Error bad amount")
			return fmt.Errorf("invalid amount: %s", cCtx.Args().Get(5))
		}

		data, err := definition.ABIPortal.PackMethod(
			definition.RegisterDepositMethodName,
			btcTxHash,
			blockHeader,
			merkleProof,
			uint32(txIndex),
			depositorAddr,
			amount,
		)
		if err != nil {
			fmt.Println("Error packing RegisterDeposit data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PortalContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Println("Registering Bitcoin deposit...")
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending RegisterDeposit tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPortalRegisterRelayer = &cli.Command{
	Name:  "portal.registerRelayer",
	Usage: "bondAmount",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.registerRelayer bondAmount")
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

		bondAmount, ok := new(big.Int).SetString(cCtx.Args().Get(0), 10)
		if !ok {
			fmt.Println("Error bad bondAmount")
			return fmt.Errorf("invalid bondAmount: %s", cCtx.Args().Get(0))
		}

		data, err := definition.ABIPortal.PackMethod(
			definition.RegisterRelayerMethodName,
			bondAmount,
		)
		if err != nil {
			fmt.Println("Error packing RegisterRelayer data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PortalContract,
			z.ZToken(),
			bondAmount,
			data,
		)

		fmt.Printf("Registering as Portal relayer with bond %s...\n", bondAmount)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending RegisterRelayer tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPortalGetRelayer = &cli.Command{
	Name:  "portal.getRelayer",
	Usage: "address",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.getRelayer address")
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

		var result definition.RelayerInfo
		err = z.Call(&result, "embedded.portal.getRelayerInfo", addr)
		if err != nil {
			fmt.Println("Error getting relayer info:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling relayer info:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliPortalWithdrawalRequest = &cli.Command{
	Name:  "portal.withdrawalRequest",
	Usage: "depositId btcDestinationHex amount",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 3 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.withdrawalRequest depositId btcDestinationHex amount")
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

		depositId, err := types.ParseHash(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad depositId:", err)
			return err
		}

		btcDestination, err := hex.DecodeString(cCtx.Args().Get(1))
		if err != nil {
			fmt.Println("Error bad btcDestinationHex:", err)
			return err
		}

		amount, ok := new(big.Int).SetString(cCtx.Args().Get(2), 10)
		if !ok {
			fmt.Println("Error bad amount")
			return fmt.Errorf("invalid amount: %s", cCtx.Args().Get(2))
		}

		data, err := definition.ABIPortal.PackMethod(
			definition.WithdrawalRequestMethodName,
			depositId,
			btcDestination,
			amount,
		)
		if err != nil {
			fmt.Println("Error packing WithdrawalRequest data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PortalContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Println("Creating withdrawal request...")
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending WithdrawalRequest tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPortalGetWithdrawal = &cli.Command{
	Name:  "portal.getWithdrawal",
	Usage: "requestId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.getWithdrawal requestId")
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

		requestId, err := types.ParseHash(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad requestId:", err)
			return err
		}

		var result definition.PortalWithdrawalRequest
		err = z.Call(&result, "embedded.portal.getWithdrawalRequest", requestId)
		if err != nil {
			fmt.Println("Error getting withdrawal request:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling withdrawal request:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliPortalGetWithdrawalCount = &cli.Command{
	Name:  "portal.getWithdrawalCount",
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

		var result uint64
		err = z.Call(&result, "embedded.portal.getWithdrawalCount")
		if err != nil {
			fmt.Println("Error getting withdrawal count:", err)
			return err
		}

		fmt.Printf("Total withdrawal count: %d\n", result)
		return nil
	},
}

var znnCliPortalApproveWithdrawal = &cli.Command{
	Name:  "portal.approveWithdrawal",
	Usage: "requestId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.approveWithdrawal requestId")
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

		requestId, err := types.ParseHash(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad requestId:", err)
			return err
		}

		data, err := definition.ABIPortal.PackMethod(
			definition.ApproveWithdrawalMethodName,
			requestId,
		)
		if err != nil {
			fmt.Println("Error packing ApproveWithdrawal data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PortalContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Approving withdrawal request %s...\n", requestId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending ApproveWithdrawal tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPortalPublishDKG = &cli.Command{
	Name:  "portal.publishDKG",
	Usage: "epoch transcriptHash relayerCount",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 3 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.publishDKG epoch transcriptHash relayerCount")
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

		epoch, err := strconv.ParseUint(cCtx.Args().Get(0), 10, 64)
		if err != nil {
			fmt.Println("Error bad epoch:", err)
			return err
		}

		transcriptHash, err := types.ParseHash(cCtx.Args().Get(1))
		if err != nil {
			fmt.Println("Error bad transcriptHash:", err)
			return err
		}

		relayerCount, err := strconv.ParseUint(cCtx.Args().Get(2), 10, 64)
		if err != nil {
			fmt.Println("Error bad relayerCount:", err)
			return err
		}

		data, err := definition.ABIPortal.PackMethod(
			definition.PublishDKGTranscriptMethodName,
			epoch,
			transcriptHash,
			relayerCount,
		)
		if err != nil {
			fmt.Println("Error packing PublishDKGTranscript data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PortalContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Publishing DKG transcript for epoch %d...\n", epoch)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending PublishDKGTranscript tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPortalGetDKG = &cli.Command{
	Name:  "portal.getDKG",
	Usage: "epoch",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.getDKG epoch")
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

		epoch, err := strconv.ParseUint(cCtx.Args().Get(0), 10, 64)
		if err != nil {
			fmt.Println("Error bad epoch:", err)
			return err
		}

		var result definition.DKGTranscriptInfo
		err = z.Call(&result, "embedded.portal.getDKGTranscript", epoch)
		if err != nil {
			fmt.Println("Error getting DKG transcript:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling DKG transcript:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliPortalRotateEpoch = &cli.Command{
	Name:  "portal.rotateEpoch",
	Usage: "newEpochKeyHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.rotateEpoch newEpochKeyHex")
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

		newEpochKey, err := hex.DecodeString(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad newEpochKeyHex:", err)
			return err
		}

		data, err := definition.ABIPortal.PackMethod(
			definition.RotateEpochMethodName,
			newEpochKey,
		)
		if err != nil {
			fmt.Println("Error packing RotateEpoch data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PortalContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Println("Rotating epoch...")
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending RotateEpoch tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPortalGetEpoch = &cli.Command{
	Name:  "portal.getEpoch",
	Usage: "epochNumber",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("portal.getEpoch epochNumber")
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

		epochNumber, err := strconv.ParseUint(cCtx.Args().Get(0), 10, 64)
		if err != nil {
			fmt.Println("Error bad epochNumber:", err)
			return err
		}

		var result definition.EpochInfo
		err = z.Call(&result, "embedded.portal.getEpochInfo", epochNumber)
		if err != nil {
			fmt.Println("Error getting epoch info:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling epoch info:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliPortalGetCurrentEpoch = &cli.Command{
	Name:  "portal.getCurrentEpoch",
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

		var result uint64
		err = z.Call(&result, "embedded.portal.getCurrentEpochNumber")
		if err != nil {
			fmt.Println("Error getting current epoch number:", err)
			return err
		}

		fmt.Printf("Current epoch number: %d\n", result)
		return nil
	},
}
