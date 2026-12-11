package accelerate

import (
	"math"
	"testing"
)

func checkMatrixCoeff(t *testing.T, matrixName, field string, v float32) {
	t.Helper()
	f := float64(v)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		t.Errorf("%s.%s = %v, want finite float32", matrixName, field, v)
		return
	}
	if v == 0 {
		t.Errorf("%s.%s = 0, want non-zero coefficient", matrixName, field)
		return
	}
	if math.Abs(f) > 10 {
		t.Errorf("%s.%s = %v, out of expected color-matrix range [-10, 10]", matrixName, field, v)
	}
}

func TestVImageMatrixGlobalsDereferenced(t *testing.T) {
	argbToYpCbCr := []struct {
		name string
		m    VImage_ARGBToYpCbCrMatrix
	}{
		{"KvImage_ARGBToYpCbCrMatrix_ITU_R_601_4", KvImage_ARGBToYpCbCrMatrix_ITU_R_601_4},
		{"KvImage_ARGBToYpCbCrMatrix_ITU_R_709_2", KvImage_ARGBToYpCbCrMatrix_ITU_R_709_2},
	}
	for _, tc := range argbToYpCbCr {
		checkMatrixCoeff(t, tc.name, "R_Yp", tc.m.R_Yp)
		checkMatrixCoeff(t, tc.name, "G_Yp", tc.m.G_Yp)
		checkMatrixCoeff(t, tc.name, "B_Yp", tc.m.B_Yp)
		checkMatrixCoeff(t, tc.name, "R_Cb", tc.m.R_Cb)
		checkMatrixCoeff(t, tc.name, "G_Cb", tc.m.G_Cb)
		checkMatrixCoeff(t, tc.name, "B_Cb_R_Cr", tc.m.B_Cb_R_Cr)
		checkMatrixCoeff(t, tc.name, "G_Cr", tc.m.G_Cr)
		checkMatrixCoeff(t, tc.name, "B_Cr", tc.m.B_Cr)

		ypSum := float64(tc.m.R_Yp + tc.m.G_Yp + tc.m.B_Yp)
		if math.Abs(ypSum-1.0) > 1e-3 {
			t.Errorf("%s luma weights sum = %v, want ~1.0", tc.name, ypSum)
		}
		t.Logf("%s = %+v", tc.name, tc.m)
	}

	ypCbCrToARGB := []struct {
		name string
		m    VImage_YpCbCrToARGBMatrix
	}{
		{"KvImage_YpCbCrToARGBMatrix_ITU_R_601_4", KvImage_YpCbCrToARGBMatrix_ITU_R_601_4},
		{"KvImage_YpCbCrToARGBMatrix_ITU_R_709_2", KvImage_YpCbCrToARGBMatrix_ITU_R_709_2},
	}
	for _, tc := range ypCbCrToARGB {
		checkMatrixCoeff(t, tc.name, "Yp", tc.m.Yp)
		checkMatrixCoeff(t, tc.name, "Cr_R", tc.m.Cr_R)
		checkMatrixCoeff(t, tc.name, "Cr_G", tc.m.Cr_G)
		checkMatrixCoeff(t, tc.name, "Cb_G", tc.m.Cb_G)
		checkMatrixCoeff(t, tc.name, "Cb_B", tc.m.Cb_B)

		if math.Abs(float64(tc.m.Yp)-1.0) > 1e-3 {
			t.Errorf("%s.Yp = %v, want ~1.0", tc.name, tc.m.Yp)
		}
		t.Logf("%s = %+v", tc.name, tc.m)
	}
}
