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

var znnCliSentinelValidatorRegisterRule = &cli.Command{
	Name:  "sentinelValidator.registerRule",
	Usage: "ruleType parametersHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 2 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("sentinelValidator.registerRule ruleType parametersHex")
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

		ruleType, err := strconv.ParseUint(cCtx.Args().Get(0), 10, 8)
		if err != nil {
			fmt.Println("Error bad ruleType:", err)
			return err
		}

		parameters, err := hex.DecodeString(cCtx.Args().Get(1))
		if err != nil {
			fmt.Println("Error bad parametersHex:", err)
			return err
		}

		data, err := definition.ABISentinelValidator.PackMethod(
			definition.RegisterValidationRuleMethodName,
			uint8(ruleType),
			parameters,
		)
		if err != nil {
			fmt.Println("Error packing RegisterValidationRule data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.SentinelValidatorContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Registering validation rule type=%d\n", ruleType)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending RegisterValidationRule tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliSentinelValidatorValidateTransition = &cli.Command{
	Name:  "sentinelValidator.validateTransition",
	Usage: "accountBlockHex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("sentinelValidator.validateTransition accountBlockHex")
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

		accountBlock, err := hex.DecodeString(cCtx.Args().Get(0))
		if err != nil {
			fmt.Println("Error bad accountBlockHex:", err)
			return err
		}

		data, err := definition.ABISentinelValidator.PackMethod(
			definition.ValidateTransitionMethodName,
			accountBlock,
		)
		if err != nil {
			fmt.Println("Error packing ValidateTransition data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.SentinelValidatorContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Println("Validating account block transition...")
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending ValidateTransition tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliSentinelValidatorGetValidationStatus = &cli.Command{
	Name:  "sentinelValidator.getValidationStatus",
	Usage: "blockHash",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("sentinelValidator.getValidationStatus blockHash")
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

		blockHash := types.HexToHashPanic(cCtx.Args().Get(0))

		data, err := definition.ABISentinelValidator.PackMethod(
			definition.GetValidationStatusMethodName,
			blockHash,
		)
		if err != nil {
			fmt.Println("Error packing GetValidationStatus data:", err)
			return err
		}

		block := template.CallContract(
			z.ProtocolVersion(),
			z.ChainIdentifier(),
			types.SentinelValidatorContract,
			z.ZToken(),
			common.Big0,
			data,
		)

		fmt.Printf("Getting validation status for block %v\n", blockHash)
		_, err = utils.Send(z, block, kp, false)
		if err != nil {
			fmt.Println("Error sending GetValidationStatus tx:", err)
			return err
		}

		fmt.Println("Done")
		return nil
	},
}

var znnCliSentinelValidatorGetValidationRule = &cli.Command{
	Name:  "sentinelValidator.getValidationRule",
	Usage: "ruleIndex",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("sentinelValidator.getValidationRule ruleIndex")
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

		ruleIndex, err := strconv.ParseUint(cCtx.Args().Get(0), 10, 32)
		if err != nil {
			fmt.Println("Error bad ruleIndex:", err)
			return err
		}

		var result definition.ValidationRule
		err = z.Call(&result, "embedded.sentinelValidator.getValidationRule", uint32(ruleIndex))
		if err != nil {
			fmt.Println("Error getting validation rule:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling validation rule:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliSentinelValidatorGetValidationResult = &cli.Command{
	Name:  "sentinelValidator.getValidationResult",
	Usage: "blockHash",
	Action: func(cCtx *cli.Context) error {
		if cCtx.NArg() != 1 {
			fmt.Println("Incorrect number of arguments. Expected:")
			fmt.Println("sentinelValidator.getValidationResult blockHash")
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

		blockHash := types.HexToHashPanic(cCtx.Args().Get(0))

		var result definition.ValidationResult
		err = z.Call(&result, "embedded.sentinelValidator.getValidationResult", blockHash)
		if err != nil {
			fmt.Println("Error getting validation result:", err)
			return err
		}

		j, err := json.MarshalIndent(&result, "", "  ")
		if err != nil {
			fmt.Println("Error marshaling validation result:", err)
			return err
		}
		fmt.Println(string(j))

		return nil
	},
}

var znnCliSentinelValidatorGetRuleCount = &cli.Command{
	Name:  "sentinelValidator.getRuleCount",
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

		var result uint32
		err = z.Call(&result, "embedded.sentinelValidator.getRuleCount")
		if err != nil {
			fmt.Println("Error getting rule count:", err)
			return err
		}

		fmt.Printf("Total validation rules: %d\n", result)
		return nil
	},
}
