package utils

import (
	"math"
	"math/rand"
)

// SumSlice 计算切片总和
func SumSlice(slice []int) int {
	total := 0
	for _, v := range slice {
		total += v
	}
	return total
}
func CheckZero(v int, defaultValue int) int {
	if v == 0 {
		return defaultValue
	}
	return v
}

func Percent[T int | int64 | float64](num int, percent T) T {
	result := float64(num) * float64(percent) / 100.0
	if _, ok := any(percent).(float64); ok {
		return T(result)
	}
	return T(math.Round(result))
}

// Lerp 线性插值函数
func Lerp(a, b, t float64, precision int) float64 {
	v := a + t*(b-a)

	if precision < 0 {
		precision = 2
	}

	// 计算乘以10的精度次方
	pow := math.Pow(10, float64(precision))
	return math.Round(v*pow) / pow
}

type Weight struct {
	Weights []int // 权重值
}

// Random 根据权重随机选择一个索引
func (w *Weight) Random() int {
	totalWeight := SumSlice(w.Weights)
	if totalWeight == 0 {
		return -1 // 如果总权重为0，返回-1表示无效
	}

	randValue := rand.Intn(totalWeight)
	currentWeight := 0

	for i, weight := range w.Weights {
		currentWeight += weight
		if randValue < currentWeight {
			return i
		}
	}

	return -1 // 理论上不会到这里
}
