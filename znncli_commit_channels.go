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

var znnCliCommitChannelsCreateChannel = &cli.Command{
	Name:  "commitChannels.createChannel",
	Usage: "name",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitChannels.createChannel name")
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

		name := cCtx.Args().Get(0)

		data, err := definition.ABICommitChannels.PackMethod(
			definition.CreateChannelMethodName,
			name,
		)
		if err != nil {
			fmt.Println("Error packing CreateChannel data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.CommitChannelsContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Creating commit channel: name=%v\n", name)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending CreateChannel tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliCommitChannelsSubmitClaim = &cli.Command{
	Name:  "commitChannels.submitClaim",
	Usage: "channelId claimType payloadHex parentClaimId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 4 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitChannels.submitClaim channelId claimType payloadHex parentClaimId")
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

		channelId := types.HexToHashPanic(cCtx.Args().Get(0))

		claimType, err := strconv.ParseUint(cCtx.Args().Get(1), 10, 8)
		if err != nil {
			fmt.Println("Error bad claimType:", err)
			return err
		}

		payload, err := hex.DecodeString(cCtx.Args().Get(2))
		if err != nil {
			fmt.Println("Error bad payloadHex:", err)
			return err
		}

		parentClaimId := types.HexToHashPanic(cCtx.Args().Get(3))

		data, err := definition.ABICommitChannels.PackMethod(
			definition.SubmitClaimMethodName,
			channelId,
			uint8(claimType),
			payload,
			parentClaimId,
		)
		if err != nil {
			fmt.Println("Error packing SubmitClaim data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.CommitChannelsContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Submitting claim to channel %v\n", channelId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending SubmitClaim tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliCommitChannelsResolveClaim = &cli.Command{
	Name:  "commitChannels.resolveClaim",
	Usage: "claimId resolutionHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 2 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitChannels.resolveClaim claimId resolutionHex")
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

		claimId := types.HexToHashPanic(cCtx.Args().Get(0))

		resolution, err := hex.DecodeString(cCtx.Args().Get(1))
		if err != nil {
			fmt.Println("Error bad resolutionHex:", err)
			return err
		}

		data, err := definition.ABICommitChannels.PackMethod(
			definition.ResolveClaimMethodName,
			claimId,
			resolution,
		)
		if err != nil {
			fmt.Println("Error packing ResolveClaim data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.CommitChannelsContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Resolving claim %v\n", claimId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending ResolveClaim tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliCommitChannelsTombstoneClaim = &cli.Command{
	Name:  "commitChannels.tombstoneClaim",
	Usage: "claimId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitChannels.tombstoneClaim claimId")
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

		claimId := types.HexToHashPanic(cCtx.Args().Get(0))

		data, err := definition.ABICommitChannels.PackMethod(
			definition.TombstoneClaimMethodName,
			claimId,
		)
		if err != nil {
			fmt.Println("Error packing TombstoneClaim data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.CommitChannelsContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Tombstoning claim %v\n", claimId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending TombstoneClaim tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliCommitChannelsFreezeChannel = &cli.Command{
	Name:  "commitChannels.freezeChannel",
	Usage: "channelId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitChannels.freezeChannel channelId")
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

		channelId := types.HexToHashPanic(cCtx.Args().Get(0))

		data, err := definition.ABICommitChannels.PackMethod(
			definition.FreezeChannelMethodName,
			channelId,
		)
		if err != nil {
			fmt.Println("Error packing FreezeChannel data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.CommitChannelsContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Freezing channel %v\n", channelId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending FreezeChannel tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliCommitChannelsGetChannel = &cli.Command{
	Name:  "commitChannels.getChannel",
	Usage: "channelId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitChannels.getChannel channelId")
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

		channelId := types.HexToHashPanic(cCtx.Args().Get(0))

		var result definition.ChannelInfo
		err = z.Call(&result, "embedded.commitChannels.getChannelInfo", channelId)
		if err != nil {
			fmt.Println("Error getting channel info:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling channel info:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliCommitChannelsGetClaim = &cli.Command{
	Name:  "commitChannels.getClaim",
	Usage: "claimId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("commitChannels.getClaim claimId")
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

		claimId := types.HexToHashPanic(cCtx.Args().Get(0))

		var result definition.ClaimInfo
		err = z.Call(&result, "embedded.commitChannels.getClaimInfo", claimId)
		if err != nil {
			fmt.Println("Error getting claim info:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling claim info:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}
