// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package apikeys

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// Do not let pflag infer a numeric base from leading zeroes on destructive
// commands. Apply the same range and syntax to single IDs and ID lists.
func decimalID(text string) (int, error) {
	id, err := strconv.ParseUint(text, 10, 31)
	if err != nil || id == 0 || text[0] == '0' {
		return 0, fmt.Errorf("expected a decimal ID from 1 to 2147483647 without leading zeroes")
	}
	return int(id), nil
}

type idValue int

func (v *idValue) Set(text string) error {
	id, err := decimalID(text)
	if err == nil {
		*v = idValue(id)
	}
	return err
}
func (v *idValue) String() string { return strconv.Itoa(int(*v)) }
func (v *idValue) Type() string   { return "int" }

func idFlag(cmd *cobra.Command, key, usage string) {
	cmd.Flags().Var(new(idValue), key, usage)
}

func idList(cmd *cobra.Command, key string) ([]int, error) {
	values, err := cmd.Flags().GetStringSlice(key)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("empty --%s", key)
	}
	ids := make([]int, len(values))
	for i, value := range values {
		ids[i], err = decimalID(value)
		if err != nil {
			return nil, fmt.Errorf("--%s: %w", key, err)
		}
	}
	return ids, nil
}
