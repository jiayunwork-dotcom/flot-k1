package series

import "fmt"

func flattenChainErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("chain rejected")
}
