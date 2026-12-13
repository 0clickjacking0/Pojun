package server

import "testing"

// workerScaler 的纯逻辑单测（issue #150）：扩容名册、缩容从队尾回收、编号稳定。
func TestWorkerScalerAddTrimNextName(t *testing.T) {
	s := newWorkerScaler(3)
	for _, n := range []string{"work#1", "work#2", "work#3"} {
		s.add(n)
	}
	if got := s.count(); got != 3 {
		t.Fatalf("count = %d, want 3", got)
	}
	if got := s.nextName(); got != "work#4" {
		t.Fatalf("nextName = %q, want work#4", got)
	}
	// 缩容 1：回收编号最大的 work#3，channel 关闭
	retired := s.trim(1)
	if len(retired) != 1 || retired[0] != "work#3" {
		t.Fatalf("trim(1) = %v, want [work#3]", retired)
	}
	select {
	case <-(<-chan struct{})(nil):
	default:
	}
	if s.retire["work#3"] != nil {
		t.Fatalf("work#3 retire channel should be removed from the map")
	}
	// 再缩 2 个 → 名册清空
	if got := s.trim(5); len(got) != 2 || got[0] != "work#2" || got[1] != "work#1" {
		t.Fatalf("trim(5) = %v, want [work#2 work#1]", got)
	}
	if got := s.count(); got != 0 {
		t.Fatalf("count = %d, want 0", got)
	}
	// 重新扩容编号稳定递增：名册空 → work#1，加一个 → work#2
	if got := s.nextName(); got != "work#1" {
		t.Fatalf("after trim-all nextName = %q, want work#1 (stable numbering)", got)
	}
	s.add(s.nextName())
	if got := s.nextName(); got != "work#2" {
		t.Fatalf("after re-add nextName = %q, want work#2", got)
	}
}

func TestWorkerScalerRetireAll(t *testing.T) {
	s := newWorkerScaler(3)
	chans := make([]<-chan struct{}, 0, 3)
	for _, n := range []string{"work#1", "work#2", "work#3"} {
		chans = append(chans, s.add(n))
	}
	s.retireAll()
	for i, ch := range chans {
		select {
		case <-ch: // 已关闭 ✓
		default:
			t.Fatalf("chan %d not closed after retireAll", i)
		}
	}
	if s.count() != 0 {
		t.Fatalf("count = %d, want 0", s.count())
	}
}
