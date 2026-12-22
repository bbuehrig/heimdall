package post

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
)

func mailOpenURL(messageID string) string {
	id := strings.TrimSpace(messageID)
	if id == "" {
		return ""
	}
	id = strings.TrimPrefix(id, "<")
	id = strings.TrimSuffix(id, ">")
	return "message://" + url.PathEscape("<"+id+">")
}

func openMailClient(messageID string) error {
	target := mailOpenURL(messageID)
	if target == "" {
		return fmt.Errorf("mail has no message id")
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}

func (s *Service) OpenMail(messageID string) error {
	return openMailClient(messageID)
}

func (s *Service) OpenReceipt(id string) error {
	item, _, err := s.loadPending(id)
	if err != nil {
		return err
	}
	return openMailClient(item.MessageID)
}

func (s *Service) OpenJournal(id string) error {
	entry, err := s.journalByID(id)
	if err != nil {
		return err
	}
	return openMailClient(entry.MessageID)
}
