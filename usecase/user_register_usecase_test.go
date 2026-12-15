package usecase

import (
	"errors"
	"kaizen/model"
	"strings"
	"testing"
)

func TestValidateInput(t *testing.T) {
	tests := []struct {
		desc    string // ケース名
		name    string
		age     int
		wantErr bool // エラーになるべきなら true
	}{
		// --- 元のケース（wantErr の値を反転） ---
		{desc: "nameが空", name: "", age: 20, wantErr: true},
		{desc: "nameが50文字より大きい", name: strings.Repeat("a", 51), age: 20, wantErr: true},
		{desc: "ageが20歳より若い", name: "test", age: 19, wantErr: true},
		{desc: "ageが80歳より上", name: "test", age: 81, wantErr: true},
		{desc: "nameが空でageが20歳より若い", name: "", age: 19, wantErr: true},
		{desc: "okな場合", name: "test", age: 20, wantErr: false},

		// --- 追加した境界値のケース ---
		{desc: "nameがちょうど50文字", name: strings.Repeat("a", 50), age: 20, wantErr: false},
		{desc: "日本語のnameがちょうど50文字", name: strings.Repeat("あ", 50), age: 20, wantErr: false},
		{desc: "日本語のnameが51文字", name: strings.Repeat("あ", 51), age: 20, wantErr: true},
		{desc: "ageがちょうど80歳", name: "test", age: 80, wantErr: false},
		{desc: "ageが0（未入力）", name: "test", age: 0, wantErr: true},
		{desc: "ageが負の数", name: "test", age: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			// 表の名前と年齢から model.User を作って渡す
			user := model.User{Name: tt.name, Age: tt.age}
			err := validateInput(user)

			// エラーが返ったかどうかを bool にして比べる
			gotErr := err != nil
			if gotErr != tt.wantErr {
				t.Fatalf("validateInput(name=%q, age=%d) error = %v, wantErr %v",
					tt.name, tt.age, err, tt.wantErr)
			}

			// エラーになった場合は，入力エラーの印が入っているかも確かめる
			if err != nil && !errors.Is(err, ErrInvalidInput) {
				t.Errorf("error = %v, want ErrInvalidInput", err)
			}
		})
	}
}
