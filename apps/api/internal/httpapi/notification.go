package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	items, err := s.notifications.List(r.Context(), userIDFrom(r.Context()), 30)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	count, err := s.notifications.UnreadCount(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, notificationCollectionBody{Notifications: notificationsFrom(items), UnreadCount: count})
}

func (s *Server) unreadNotificationCount(w http.ResponseWriter, r *http.Request) {
	count, err := s.notifications.UnreadCount(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, notificationCountBody{UnreadCount: count})
}

func (s *Server) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "notificationID"))
	if err != nil {
		s.fail(w, r, malformedID("notification_id"))
		return
	}
	item, err := s.notifications.MarkRead(r.Context(), userIDFrom(r.Context()), id, time.Now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, notificationFrom(item))
}

func (s *Server) markAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	if err := s.notifications.MarkAllRead(r.Context(), userIDFrom(r.Context()), time.Now()); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) streamNotifications(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	stream, unsubscribe := s.notifications.Subscribe(userIDFrom(r.Context()))
	defer unsubscribe()
	count, err := s.notifications.UnreadCount(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	_, _ = fmt.Fprint(w, "retry: 5000\n")
	if err := writeNotificationEvent(w, "sync", "", notificationCountBody{UnreadCount: count}); err != nil {
		return
	}
	flusher.Flush()
	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			_, _ = fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		case live, open := <-stream:
			if !open {
				return
			}
			count, err := s.notifications.UnreadCount(r.Context(), userIDFrom(r.Context()))
			if err != nil {
				return
			}
			if live.Notification == nil {
				if err := writeNotificationEvent(w, "sync", "", notificationCountBody{UnreadCount: count}); err != nil {
					return
				}
				flusher.Flush()
				continue
			}
			item := *live.Notification
			payload := notificationEventBody{Notification: notificationFrom(item), UnreadCount: count}
			if err := writeNotificationEvent(w, "notification", item.ID.String(), payload); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func writeNotificationEvent(w http.ResponseWriter, event, id string, body any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	if id != "" {
		if _, err = fmt.Fprintf(w, "id: %s\n", id); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, payload)
	return err
}
