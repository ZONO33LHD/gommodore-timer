package sound

import "fmt"

// Bell sends a terminal bell character to notify the user.
func Bell() {
	fmt.Print("\a")
}
