package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/nonozone/MailCli/pkg/parser"
	"github.com/spf13/cobra"
)

func newParseCmd() *cobra.Command {
	var (
		format          string
		saveAttachments string
	)

	cmd := &cobra.Command{
		Use:   "parse [file|-]",
		Short: "Parse an email into normalized JSON",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := readInput(cmd, args[0])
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

	cmd.Flags().StringVar(&format, "format", "json", "output format: json, yaml, table")
	cmd.Flags().StringVar(&saveAttachments, "save-attachments", "", "directory to save message attachments to")
	return cmd
}

func readInput(cmd *cobra.Command, arg string) ([]byte, error) {
	if arg == "-" {
		return io.ReadAll(cmd.InOrStdin())
	}

	return os.ReadFile(arg)
}
