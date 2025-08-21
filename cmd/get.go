package cmd

import (
	"apisnoop/pkg/api"
	"apisnoop/pkg/utils"

	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
    Use:   "get [url]",
    Short: "Make a GET request and pretty print JSON response",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        client := api.NewClient()
        result, err := client.GetJSON(args[0])
        if err != nil {
            utils.PrintError(err)
            return
        }
        println(result)
    },
}

func init() {
    rootCmd.AddCommand(getCmd)
}
