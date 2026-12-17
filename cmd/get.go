package cmd

import (
	"fmt"
	"strings"

	"github.com/nonozone/MailCli/pkg/parser"
	"github.com/spf13/cobra"
)

func newGetCmd() *cobra.Command {
	var (
		configPath      string
		account         string
		mailbox         string
		format          string
		saveAttachments string
	)

	cmd := &cobra.Command{
		Use:   "get [id]",
		Short: "Fetch and parse a message by id",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			selectedAccount, err := resolveSelectedAccount(configPath, account, "")
			if err != nil {
				return err
			}
			if mb := strings.TrimSpace(mailbox); mb != "" {
				selectedAccount.Mailbox = mb
			}

			drv, err := driverFactoryFunc(selectedAccount)
			if err != nil {
				return err
			}

			raw, err := drv.FetchRaw(cmd.Context(), args[0])
			if err != nil {
				return err
			}

			if dir := strings.TrimSpace(saveAttachments); dir != "" {
				saved, err := parser.SaveAttachments(raw, dir)
				if err != nil {
					return err
				}
				if !Quiet {
					for _, p := range saved {
						fmt.Fprintf(cmd.ErrOrStderr(), "saved attachment: %s\n", p)
					}
				}
			}

			msg, err := parser.Parse(raw)
			if err != nil {
				return err
			}

			return writeMessage(cmd.OutOrStdout(), msg, format)
		},
	}

	cmd.Flags().StringVar(&configPath, "config", "", "config file path")
	cmd.Flags().StringVar(&account, "account", "", "account name override")
	cmd.Flags().StringVar(&mailbox, "mailbox", "", "mailbox override")
	cmd.Flags().StringVar(&format, "format", "json", "output format: json, yaml, table")
	cmd.Flags().StringVar(&saveAttachments, "save-attachments", "", "directory to save message attachments to")
	return cmd
}
