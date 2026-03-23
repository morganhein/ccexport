package web

// ResolveCurrentBranch extracts the active branch of messages from a conversation.
// It walks backward from current_leaf_message_uuid through parent_message_uuid
// links, then returns messages in chronological order.
// If there are no branches or current_leaf is empty, returns all messages sorted by index.
func ResolveCurrentBranch(chat *ChatData) []ChatMessage {
	if len(chat.ChatMessages) == 0 {
		return nil
	}

	// Build a lookup by UUID.
	byUUID := make(map[string]ChatMessage, len(chat.ChatMessages))
	for _, msg := range chat.ChatMessages {
		byUUID[msg.UUID] = msg
	}

	// If no leaf specified, return all messages in index order.
	if chat.CurrentLeafMessageUUID == "" {
		return sortByIndex(chat.ChatMessages)
	}

	// Walk backward from the leaf.
	leaf, ok := byUUID[chat.CurrentLeafMessageUUID]
	if !ok {
		return sortByIndex(chat.ChatMessages)
	}

	var branch []ChatMessage
	current := leaf
	for {
		branch = append(branch, current)
		if current.ParentMessageUUID == nil || *current.ParentMessageUUID == "" {
			break
		}
		parent, ok := byUUID[*current.ParentMessageUUID]
		if !ok {
			break
		}
		current = parent
	}

	// Reverse to chronological order.
	for i, j := 0, len(branch)-1; i < j; i, j = i+1, j-1 {
		branch[i], branch[j] = branch[j], branch[i]
	}

	return branch
}

func sortByIndex(msgs []ChatMessage) []ChatMessage {
	sorted := make([]ChatMessage, len(msgs))
	copy(sorted, msgs)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j].Index < sorted[j-1].Index; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	return sorted
}
