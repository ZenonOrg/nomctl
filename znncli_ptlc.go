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

var znnCliPtlcCreate = &cli.Command{
	Name:  "ptlc.create",
	Usage: "pointLockedAddress expirationTime pointLockHex tokenStandard amount",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 5 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("ptlc.create pointLockedAddress expirationTime pointLockHex tokenStandard amount")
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

		pointLockedAddress, err := types.ParseAddress(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad pointLockedAddress:", err)
			return err
		}

		expirationTime, err := strconv.ParseInt(cCtx.Args().Get(1), 10, 64)
		if err != nil {
			fmt.Println("Error bad expirationTime:", err)
			return err
		}

		pointLockHex := cCtx.Args().Get(2)
		pointLock, err := hex.DecodeString(pointLockHex)
		if err != nil {
			fmt.Println("Error bad pointLockHex:", err)
			return err
		}

		zts, err := getTokenStandard(cCtx.Args().Get(3))
		if err != nil {
			fmt.Println("Error bad tokenStandard:", err)
			return err
		}

		token, err := z.Embedded.Token.GetByZts(zts)
		if err != nil {
			fmt.Println("Error fetching token info:", err)
			return err
		}

		amount := big.NewInt(0)
		amount, ok := amount.SetString(cCtx.Args().Get(4), 10)
		if !ok {
			fmt.Println("Error: bad amount")
			return nil
		}
		amount = amount.Mul(amount, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(token.Decimals)), nil))

		data, err := definition.ABIPtlc.PackMethod(
			definition.CreatePtlcMethodName,
			pointLockedAddress,
			expirationTime,
			pointLock,
		)
		if err != nil {
			fmt.Println("Error packing PTLC create data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PtlcContract,
			zts,
			amount,
			data,
		)

		fmt.Printf("Creating PTLC: pointLocked=%v expirationTime=%v token=%v amount=%v\n",
			pointLockedAddress, expirationTime, zts, formatAmount(amount, token.Decimals))
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending PTLC create tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPtlcUnlock = &cli.Command{
	Name:  "ptlc.unlock",
	Usage: "id scalarHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 2 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("ptlc.unlock id scalarHex")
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

		ptlcId := types.HexToHashPanic(cCtx.Args().Get(0))

		scalarHex := cCtx.Args().Get(1)
		scalar, err := hex.DecodeString(scalarHex)
		if err != nil {
			fmt.Println("Error bad scalarHex:", err)
			return err
		}

		data, err := definition.ABIPtlc.PackMethod(
			definition.UnlockPtlcMethodName,
			ptlcId,
			scalar,
		)
		if err != nil {
			fmt.Println("Error packing PTLC unlock data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PtlcContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Unlocking PTLC with id %v\n", ptlcId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending PTLC unlock tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPtlcReclaim = &cli.Command{
	Name:  "ptlc.reclaim",
	Usage: "id",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("ptlc.reclaim id")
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

		ptlcId := types.HexToHashPanic(cCtx.Args().Get(0))

		data, err := definition.ABIPtlc.PackMethod(
			definition.ReclaimPtlcMethodName,
			ptlcId,
		)
		if err != nil {
			fmt.Println("Error packing PTLC reclaim data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.PtlcContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Reclaiming PTLC with id %v\n", ptlcId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending PTLC reclaim tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliPtlcGetById = &cli.Command{
	Name:  "ptlc.getById",
	Usage: "id",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("ptlc.getById id")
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

		ptlcId := types.HexToHashPanic(cCtx.Args().Get(0))

		var result definition.PtlcInfo
		err = z.Call(&result, "embedded.ptlc.getById", ptlcId)
		if err != nil {
			fmt.Println("Error getting PTLC info:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling PTLC info:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}
