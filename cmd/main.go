package main

/*

전체 숫자 범위: $1$부터 $45$까지의 정수입니다. (0이나 46 이상의 숫자는 존재하지 않습니다.)
추첨 숫자 개수: 한 게임(1회 추첨)당 총 7개의 숫자가 추출됩니다.

당첨 번호: 6개 (1등 결정의 핵심)

보너스 번호: 1개 (2등과 3등을 구분하기 위한 추가 번호)

*/

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"
)

func main() {
	fmt.Println("로또 추첨기")
	var result string
	result = LX_DrawLottery()
	LX_Print(result)
}

func LX_Print(lottery string) {
	parts := strings.FieldsFunc(lottery, func(r rune) bool {
		return r == ','
	})
	for _, p := range parts {
		fmt.Println(strings.TrimSpace(p))
		time.Sleep(1 * time.Second)
	}
}

func LX_DrawLottery() string {
	nums := make([]int, 0, 7)
	for len(nums) < 7 {
		n, _ := rand.Int(rand.Reader, big.NewInt(45))
		v := int(n.Int64()) + 1
		isDup := false
		for _, existing := range nums {
			if existing == v {
				isDup = true
				break
			}
		}
		if !isDup {
			nums = append(nums, v)
		}
	}

	main := nums[:6]
	bonus := nums[6]
	sort.Ints(main)

	return fmt.Sprintf("%d, %d, %d, %d, %d, %d, %d", main[0], main[1], main[2], main[3], main[4], main[5], bonus)
}
