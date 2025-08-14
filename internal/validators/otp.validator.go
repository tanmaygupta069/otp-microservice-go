package validators

import "strconv"

func IsValidOtp(otp string) bool {
    if _, err := strconv.Atoi(otp); err != nil {
        return false
    }

    if len(otp) != 6 {
        return false
    }
    return true
}