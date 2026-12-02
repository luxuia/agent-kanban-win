package main

import "testing"

func TestTranslate(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "zh-Hans")
	if got := T("New task"); got != "新建任务" {
		t.Errorf("Chinese: got %q", got)
	}
	if got := T("Tell %s something: it gets it when this turn ends"); got != "告诉 %s 一些内容：本回合结束后它会收到" {
		t.Errorf("Chinese format: got %q", got)
	}
	t.Setenv("MYGO_LOCALE", "en")
	if got := T("New task"); got != "New task" {
		t.Errorf("English: got %q", got)
	}
}
