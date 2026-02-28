package myMath

import "testing"

func TestFindMin(t *testing.T) {
	result := FindMin(3, 1, 5)
	if result != 1 {
		t.Errorf("Очікували 1, отримали %f", result)
	}
}

func TestFindAvg(t *testing.T) {
	result := FindAvg(3, 6, 9)
	if result != 6 {
		t.Errorf("Очікували 6, отримали %f", result)
	}
}

func TestFindRes(t *testing.T) {
	result, err := FindRes(2, 4)
	if err != nil {
		t.Errorf("Не очікували помилку")
	}
	if result != -2 {
		t.Errorf("Очікували -2, отримали %f", result)
	}
}

func TestFindRes_Error(t *testing.T) {
	_, err := FindRes(0, 4)
	if err == nil {
		t.Errorf("Очікували помилку при a = 0")
	}
}