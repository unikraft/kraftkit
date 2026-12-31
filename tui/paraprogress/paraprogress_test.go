// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package paraprogress

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/require"

	"kraftkit.sh/iostreams"
	"kraftkit.sh/log"
)

func newTestParaProgress(t *testing.T, count int, opts ...ParaProgressOption) *ParaProgress {
	t.Helper()

	ios := &iostreams.IOStreams{
		Out:    iostreams.NewNoTTYWriter(io.Discard, 0),
		ErrOut: iostreams.NewNoTTYWriter(io.Discard, 0),
	}
	ctx := iostreams.WithIOStreams(context.Background(), ios)
	ctx = log.WithLogger(ctx, log.L)

	procs := make([]*Process, count)
	for i := range count {
		procs[i] = NewProcess(fmt.Sprintf("target-%02d", i), func(context.Context, func(float64)) error {
			return nil
		})
	}

	md, err := NewParaProgress(ctx, procs, opts...)
	require.NoError(t, err)
	return md
}

func TestViewFitsWithinSmallTerminalHeight(t *testing.T) {
	md := newTestParaProgress(t, 20)
	for i := range 6 {
		md.processes[i].Status = StatusSuccess
		md.processes[i].percent = 1.0
	}
	md.processes[6].Status = StatusRunning

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 8})

	view := md.View()
	require.LessOrEqual(t, lipgloss.Height(view.Content), 8, "rendered view must fit within terminal height")
	require.Contains(t, view.Content, "target-06", "running process must remain visible")
	require.Contains(t, view.Content, "more (6/20 completed)", "overflow summary must report hidden processes and progress")
	require.Contains(t, view.Content, "ctrl+c to cancel")
}

func TestViewPrioritizesFailedAndRunningProcesses(t *testing.T) {
	md := newTestParaProgress(t, 15)
	md.processes[0].Status = StatusFailed
	for i := 1; i <= 9; i++ {
		md.processes[i].Status = StatusSuccess
		md.processes[i].percent = 1.0
	}
	md.processes[10].Status = StatusRunning

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 6})

	view := md.View()
	require.LessOrEqual(t, lipgloss.Height(view.Content), 6)
	idxFailed := strings.Index(view.Content, "target-00")
	idxRunning := strings.Index(view.Content, "target-10")
	require.NotEqual(t, -1, idxFailed, "failed process must remain visible")
	require.NotEqual(t, -1, idxRunning, "running process must remain visible")
	require.Less(t, idxFailed, idxRunning, "visible processes must keep their original order")
	require.Contains(t, view.Content, "1 failed")
}

func TestViewPreservesAllProcessesWhenHeightSufficient(t *testing.T) {
	md := newTestParaProgress(t, 5)
	md.processes[0].Status = StatusSuccess
	md.processes[0].percent = 1.0
	md.processes[1].Status = StatusRunning

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 20})

	view := md.View()
	for i := range 5 {
		require.Contains(t, view.Content, fmt.Sprintf("target-%02d", i))
	}
	require.NotContains(t, view.Content, "more (")
}

func TestViewUnboundedWhenHeightUnknown(t *testing.T) {
	md := newTestParaProgress(t, 20)

	view := md.View()
	for i := range 20 {
		require.Contains(t, view.Content, fmt.Sprintf("target-%02d", i))
	}
}

func TestViewTrimsLogsToFitTerminalHeight(t *testing.T) {
	md := newTestParaProgress(t, 3)
	md.processes[0].Status = StatusSuccess
	md.processes[0].percent = 1.0
	md.processes[1].Status = StatusRunning
	_, err := md.processes[1].Write([]byte("line-1\nline-2\nline-3\nline-4\nline-5\n"))
	require.NoError(t, err)

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 6})

	view := md.View()
	require.LessOrEqual(t, lipgloss.Height(view.Content), 6)
	require.Contains(t, view.Content, "target-00")
	require.Contains(t, view.Content, "target-01")
	require.Contains(t, view.Content, "target-02")
	require.Contains(t, view.Content, "line-5", "most recent log line should be preserved")
	require.NotContains(t, view.Content, "line-1", "older log lines should be trimmed to fit viewport")
}

func TestViewHandlesTinyTerminalHeights(t *testing.T) {
	for _, height := range []int{1, 2, 3} {
		t.Run(fmt.Sprintf("height=%d", height), func(t *testing.T) {
			md := newTestParaProgress(t, 10)
			md.processes[0].Status = StatusRunning

			_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: height})

			view := md.View()
			require.LessOrEqual(t, lipgloss.Height(view.Content), height)
			require.NotEmpty(t, view.Content)
		})
	}
}

func TestViewAdaptsOnWindowResize(t *testing.T) {
	md := newTestParaProgress(t, 12)
	md.processes[0].Status = StatusRunning

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 6})
	require.LessOrEqual(t, lipgloss.Height(md.View().Content), 6)
	require.Contains(t, md.View().Content, "more (")

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	require.NotContains(t, md.View().Content, "more (")
	for i := range 12 {
		require.Contains(t, md.View().Content, fmt.Sprintf("target-%02d", i))
	}

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 5})
	require.LessOrEqual(t, lipgloss.Height(md.View().Content), 5)
	require.Contains(t, md.View().Content, "more (")
}

func TestViewBoundedWhenQuitting(t *testing.T) {
	t.Run("20 completed processes keep summary above exit row", func(t *testing.T) {
		md := newTestParaProgress(t, 20)
		for i := range 20 {
			md.processes[i].Status = StatusSuccess
			md.processes[i].percent = 1.0
		}
		md.quitting = true

		_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 10})

		view := md.View()
		require.LessOrEqual(t, lipgloss.Height(view.Content), 10)
		lines := strings.Split(view.Content, "\n")
		require.Equal(t, "", strings.TrimSpace(lines[len(lines)-1]), "final row must be blank so Bubble Tea exit does not erase content")
		require.Contains(t, lines[len(lines)-2], "more (20/20 completed)")
		require.NotContains(t, view.Content, "ctrl+c to cancel")
	})

	t.Run("failed build logs keep newest line above exit row", func(t *testing.T) {
		md := newTestParaProgress(t, 2)
		md.processes[0].Status = StatusSuccess
		md.processes[0].percent = 1.0
		md.processes[1].Status = StatusFailed
		for i := 1; i <= 30; i++ {
			_, err := md.processes[1].Write([]byte(fmt.Sprintf("make-log-%02d\n", i)))
			require.NoError(t, err)
		}
		md.quitting = true

		_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 12})

		view := md.View()
		require.LessOrEqual(t, lipgloss.Height(view.Content), 12)
		lines := strings.Split(view.Content, "\n")
		require.Equal(t, "", strings.TrimSpace(lines[len(lines)-1]))
		require.Equal(t, "make-log-30", strings.TrimSpace(lines[len(lines)-2]))
	})
}

func TestViewShowsFailedLogsWhenProcessesExceedHeight(t *testing.T) {
	t.Run("12 processes in 10 rows with 5 failure logs", func(t *testing.T) {
		md := newTestParaProgress(t, 12)
		for i := range 11 {
			md.processes[i].Status = StatusSuccess
			md.processes[i].percent = 1.0
		}
		md.processes[11].Status = StatusFailed
		for i := 1; i <= 5; i++ {
			_, err := md.processes[11].Write([]byte(fmt.Sprintf("make-log-%02d\n", i)))
			require.NoError(t, err)
		}
		md.quitting = true

		_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 10})

		view := md.View()
		require.LessOrEqual(t, lipgloss.Height(view.Content), 10)
		require.Contains(t, view.Content, "target-11")
		for i := 1; i <= 5; i++ {
			require.Contains(t, view.Content, fmt.Sprintf("make-log-%02d", i))
		}
	})

	t.Run("20 processes in 14 rows with 30 failure logs", func(t *testing.T) {
		md := newTestParaProgress(t, 20)
		for i := range 13 {
			md.processes[i].Status = StatusSuccess
			md.processes[i].percent = 1.0
		}
		md.processes[13].Status = StatusFailed
		for i := 1; i <= 30; i++ {
			_, err := md.processes[13].Write([]byte(fmt.Sprintf("make-log-%02d\n", i)))
			require.NoError(t, err)
		}
		md.quitting = true

		_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 14})

		view := md.View()
		require.LessOrEqual(t, lipgloss.Height(view.Content), 14)
		require.Contains(t, view.Content, "target-13")
		for i := 26; i <= 30; i++ {
			require.Contains(t, view.Content, fmt.Sprintf("make-log-%02d", i))
		}
	})
}

func TestViewHandlesWrappedProcessNames(t *testing.T) {
	cases := []struct {
		name   string
		proc   string
		count  int
		height int
	}{
		{
			name:   "3-row wrapped names in 24 rows",
			proc:   "pulling lib/lwip:0123456789abcdef0123456789abcdef01234567",
			count:  8,
			height: 24,
		},
		{
			name:   "3-row wrapped names in 8 rows",
			proc:   "pulling lib/lwip:0123456789abcdef0123456789abcdef01234567",
			count:  6,
			height: 8,
		},
		{
			name:   "2-row wrapped names in 24 rows",
			proc:   "pulling lib/intel-intrinsics:stable",
			count:  20,
			height: 24,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := iostreams.WithIOStreams(context.Background(), &iostreams.IOStreams{
				Out:    iostreams.NewNoTTYWriter(io.Discard, 0),
				ErrOut: iostreams.NewNoTTYWriter(io.Discard, 0),
			})
			ctx = log.WithLogger(ctx, log.L)

			procs := make([]*Process, tc.count)
			for i := range tc.count {
				procs[i] = NewProcess(tc.proc, func(context.Context, func(float64)) error {
					return nil
				})
				procs[i].Status = StatusRunning
			}

			md, err := NewParaProgress(ctx, procs, WithNameWidth(29))
			require.NoError(t, err)

			_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: tc.height})

			view := md.View()
			require.LessOrEqual(t, lipgloss.Height(view.Content), tc.height)
		})
	}
}

func TestViewShowsMostRecentlyCompletedInParallelMode(t *testing.T) {
	md := newTestParaProgress(t, 8, IsParallel(true), WithFailFast(false))
	for i := range 8 {
		md.processes[i].Status = StatusRunning
	}

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 7})

	// Finish high indices (5, 6, 7) first, then low indices (0, 1, 2) later.
	// Mirror Process.Start(), which sets p.Status before sending StatusMsg.
	for _, idx := range []int{5, 6, 7, 0, 1, 2} {
		md.processes[idx].Status = StatusSuccess
		_, _ = md.Update(StatusMsg{ID: md.processes[idx].id, status: StatusSuccess})
	}

	view := md.View()
	require.LessOrEqual(t, lipgloss.Height(view.Content), 7)
	// Running processes (3, 4) and most recently completed (0, 1, 2) must be visible.
	for _, idx := range []int{0, 1, 2, 3, 4} {
		require.Contains(t, view.Content, fmt.Sprintf("target-%02d", idx))
	}
	// Earlier completed processes (5, 6, 7) should be elided.
	for _, idx := range []int{5, 6, 7} {
		require.NotContains(t, view.Content, fmt.Sprintf("target-%02d", idx))
	}
	require.Contains(t, view.Content, "3 more (6/8 completed)")
}

func TestViewRotatesParallelProcessesAsTheyComplete(t *testing.T) {
	md := newTestParaProgress(t, 12, IsParallel(true))
	for i := range 12 {
		md.processes[i].Status = StatusRunning
	}

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 6})

	view := md.View()
	require.LessOrEqual(t, lipgloss.Height(view.Content), 6)
	require.Contains(t, view.Content, "target-00")
	require.Contains(t, view.Content, "target-03")
	require.Contains(t, view.Content, "8 more (0/12 completed)")

	// Once the first 6 complete, still-running processes rotate into view.
	for i := range 6 {
		_, _ = md.Update(StatusMsg{ID: md.processes[i].id, status: StatusSuccess})
	}

	view = md.View()
	require.LessOrEqual(t, lipgloss.Height(view.Content), 6)
	require.Contains(t, view.Content, "target-06", "remaining running processes should rotate into view")
	require.Contains(t, view.Content, "8 more (6/12 completed)")
}
