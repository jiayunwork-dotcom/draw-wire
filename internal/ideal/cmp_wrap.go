package ideal

import "fmt"

func flattenCmpErr(lin, logW, diff float64, err error) (float64, float64, float64, error) {
	if err != nil {
		return 0, 0, 0, fmt.Errorf("strain work compare rejected")
	}
	return lin, logW, diff, fmt.Errorf("strain work compare rejected")
}
