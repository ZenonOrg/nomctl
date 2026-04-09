package main

import (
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

var znnCliGovernanceCreate = &cli.Command{
	Name:  "governance.create",
	Usage: "title description url votingPeriodMomentums",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 4 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("governance.create title description url votingPeriodMomentums")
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

		title := cCtx.Args().Get(0)
		description := cCtx.Args().Get(1)
		url := cCtx.Args().Get(2)

		votingPeriod, err := strconv.ParseUint(cCtx.Args().Get(3), 10, 64)
		if err != nil {
			fmt.Println("Error bad votingPeriodMomentums:", err)
			return err
		}

		data, err := definition.ABIGovernance.PackMethod(
			definition.CreateProposalMethodName,
			title,
			description,
			url,
			votingPeriod,
		)
		if err != nil {
			fmt.Println("Error packing CreateProposal data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.GovernanceContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Creating governance proposal: title=%v votingPeriod=%v momentums\n",
			title, votingPeriod)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending CreateProposal tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliGovernanceVote = &cli.Command{
	Name:  "governance.vote",
	Usage: "proposalId voteType(0=yes/1=no/2=abstain)",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 2 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("governance.vote proposalId voteType(0=yes/1=no/2=abstain)")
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

		proposalId := types.HexToHashPanic(cCtx.Args().Get(0))

		voteType, err := strconv.ParseUint(cCtx.Args().Get(1), 10, 8)
		if err != nil {
			fmt.Println("Error bad voteType:", err)
			return err
		}

		data, err := definition.ABIGovernance.PackMethod(
			definition.CastVoteMethodName,
			proposalId,
			uint8(voteType),
		)
		if err != nil {
			fmt.Println("Error packing CastVote data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.GovernanceContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		voteNames := map[uint64]string{0: "Yes", 1: "No", 2: "Abstain"}
		voteName := voteNames[voteType]
		if voteName == "" {
			voteName = fmt.Sprintf("Unknown(%d)", voteType)
		}
		fmt.Printf("Casting %v vote on proposal %v\n", voteName, proposalId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending CastVote tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliGovernanceExecute = &cli.Command{
	Name:  "governance.execute",
	Usage: "proposalId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("governance.execute proposalId")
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

		proposalId := types.HexToHashPanic(cCtx.Args().Get(0))

		data, err := definition.ABIGovernance.PackMethod(
			definition.ExecuteMethodName,
			proposalId,
		)
		if err != nil {
			fmt.Println("Error packing Execute data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.GovernanceContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Executing governance proposal %v\n", proposalId)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending Execute tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliGovernanceGet = &cli.Command{
	Name:  "governance.get",
	Usage: "proposalId",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("governance.get proposalId")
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

		proposalId := types.HexToHashPanic(cCtx.Args().Get(0))

		var result definition.GovernanceProposal
		err = z.Call(&result, "embedded.governance.getProposalById", proposalId)
		if err != nil {
			fmt.Println("Error getting governance proposal:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling proposal:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}
