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
	md := newTestParaProgress(t, 20)
	md.processes[0].Status = StatusFailed
	md.quitting = true

	_, _ = md.Update(tea.WindowSizeMsg{Width: 80, Height: 8})

	view := md.View()
	require.LessOrEqual(t, lipgloss.Height(view.Content), 8)
	require.Contains(t, view.Content, "target-00", "failed process must not be clipped on exit")
	require.NotContains(t, view.Content, "ctrl+c to cancel")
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
		md.processes[i].Status = StatusSuccess
		md.processes[i].percent = 1.0
	}

	view = md.View()
	require.LessOrEqual(t, lipgloss.Height(view.Content), 6)
	require.Contains(t, view.Content, "target-06", "remaining running processes should rotate into view")
	require.Contains(t, view.Content, "8 more (6/12 completed)")
}
