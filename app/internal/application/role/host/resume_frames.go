package host

import "context"

func waitResumeFrame(ctx context.Context, incoming <-chan command, position coordinates) bool {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return false
		case cmd, open := <-incoming:
			if !open {
				return false
			}

			if cmd.Kind == "consent-resumed" && cmd.Generation == position.Generation && cmd.Screen == position.Screen {
				return ctx.Err() == nil
			}
		}
	}

	return false
}

func discardPriorCommands(generation int, handle func(command) string) func(command) string {
	return func(cmd command) string {
		switch cmd.Kind {
		case "select", shownInput, "reset", moveInput, buttonInput, "key", wheelInput:
			if cmd.Generation < generation {
				return ""
			}
		}

		return handle(cmd)
	}
}
