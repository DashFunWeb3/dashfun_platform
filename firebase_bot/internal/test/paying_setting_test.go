package test

import (
	"firebase_bot/internal/conf"
	"firebase_bot/internal/utils"
	"math/rand"
	"testing"
)

type PayingResult struct {
	TotalCount int //付费人数
	Amount     int //付费金额
}

func randomPayingAmount() *conf.PayingAmount {
	cfg := conf.LC().BotConfig
	totalWeight := 0
	for _, amount := range cfg.PayingAmount {
		totalWeight += amount.Weight
	}

	rnd := rand.Intn(totalWeight)
	currentWeight := 0

	for _, amount := range cfg.PayingAmount {
		currentWeight += amount.Weight
		if rnd < currentWeight {
			return &amount
		}
	}
	return nil
}

func TestPayingSetting(t *testing.T) {
	err := conf.LoadConfig()
	if err != nil {
		panic(err)
	}
	cfg := conf.LC().BotConfig
	r := &conf.Range{Min: 8, Max: 30}
	c := makeCurve(r)
	t.Logf("curve: %v\n", c)
	total := 0
	for _, i2 := range c {
		total += i2
	}
	for day, i2 := range c {
		t.Logf("第%d天付费比例%.2f%%\n", day+r.Min, float64(i2)/float64(total)*100)
	}
	totalUsers := 100000

	paidDays := make(map[int]int)

	for i2 := 0; i2 < totalUsers; i2++ {
		w := &utils.Weight{Weights: c}
		day := w.Random() + r.Min
		paidDays[day]++
	}

	for d := r.Min; d <= r.Max; d++ {
		t.Logf("第%d天付费人数: %d， 占比:%.2f%%\n", d, paidDays[d], float64(paidDays[d])/float64(totalUsers)*100)
	}

	result := make(map[int]*PayingResult)

	for i := 0; i < totalUsers; i++ {
		//记录天数和支付金额
		payDays := make([]int, 0)

		for d, r := range cfg.PayingUserRate {
			rnd := rand.Intn(10000)
			dayMin := 1
			dayMax := 7
			if rnd <= r {
				//付费了
				if d == 1 {
					dayMin = 8
					dayMax = 30
				}
				payDay := rand.Intn(dayMax-dayMin+1) + dayMin
				payDays = append(payDays, payDay)
				break
			}
		}

		if len(payDays) > 0 {
			payingAmount := randomPayingAmount()
			payAmount := (rand.Intn(payingAmount.Range.Max-payingAmount.Range.Min+1) + payingAmount.Range.Min) * 100

			for idx, payDay := range payDays {
				amt := 0
				if idx == len(payDays)-1 {
					amt = closestTopUpOption(cfg, payAmount)
				} else {
					amt = randomTopUpOption(cfg, payAmount)
					payAmount -= amt
				}

				has, ok := result[payDay]
				if !ok {
					has = &PayingResult{
						TotalCount: 0,
						Amount:     0,
					}
					result[payDay] = has
				}
				has.TotalCount++
				has.Amount += amt
			}
		}
	}

	for i := 1; i <= 30; i++ {
		if r, ok := result[i]; ok {
			t.Logf("第%d天付费人数: %d\t付费金额: %d\n", i, r.TotalCount, r.Amount)
		} else {
			t.Logf("第%d天付费人数: %d\t付费金额: %d\n", i, 0, 0)
		}
	}

	totalPayingUsers7 := 0
	totalPaying7 := 0
	for day := 1; day <= 7; day++ {
		if r, ok := result[day]; ok {
			totalPayingUsers7 += r.TotalCount
			totalPaying7 += r.Amount
		}
	}

	totalPayingUsers30 := 0
	totalPaying30 := 0
	for day := 1; day <= 30; day++ {
		if r, ok := result[day]; ok {
			totalPayingUsers30 += r.TotalCount
			totalPaying30 += r.Amount
		}
	}

	t.Logf("7日付费人数: %d 金额 %d\n", totalPayingUsers7, totalPaying7)
	t.Logf("7日付费率: %.2f%%\n", float64(totalPayingUsers7)/float64(totalUsers)*100)
	t.Logf("30日付费人数: %d 金额 %d\n", totalPayingUsers30, totalPaying30)
	t.Logf("30日付费率: %.2f%%\n", float64(totalPayingUsers30)/float64(totalUsers)*100)

	t.Logf("LVT 7: %.2f\n", float64(totalPaying7)/float64(totalUsers))
	t.Logf("LVT 30: %.2f\n", float64(totalPaying30)/float64(totalUsers))

}

func makeCurve(dayRange *conf.Range) []int {
	curve := make([]int, dayRange.Max-dayRange.Min+1)
	totalDays := dayRange.Max - dayRange.Min + 1

	// 前高后低的权重分布
	//for i := 0; i < totalDays; i++ {
	//	curve[i] = (totalDays - i) * 100 / totalDays // 权重按比例递减
	//}

	//for i := 0; i < totalDays; i++ {
	//	curve[i] = (totalDays - i) * (totalDays - i) * 100 / (totalDays * totalDays) // 权重按平方比例递减
	//}
	//三次曲线
	for i := 0; i < totalDays; i++ {
		curve[i] = (totalDays - i) * (totalDays - i) * (totalDays - i) * 10000 / (totalDays * totalDays * totalDays) // 权重按立方比例递减
	}

	return curve
}

func randomTopUpOption(cfg *conf.BotConfig, payAmount int) int {
	var validOptions []int
	for _, option := range cfg.TopUpOptions {
		if option <= payAmount {
			validOptions = append(validOptions, option)
		}
	}

	if len(validOptions) == 0 {
		return 0 // 如果没有符合条件的选项，返回 0 或其他默认值
	}

	return validOptions[rand.Intn(len(validOptions))]
}

func closestTopUpOption(cfg *conf.BotConfig, payAmount int) int {
	closest := -1
	for _, option := range cfg.TopUpOptions {
		if option <= payAmount && (closest == -1 || payAmount-option < payAmount-closest) {
			closest = option
		}
	}
	return closest
}
