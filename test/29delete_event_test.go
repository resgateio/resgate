package test

import (
	"encoding/json"
	"testing"
)

func TestDeleteEvent_OnModel_SentToClient(t *testing.T) {
	runTest(t, func(s *Session) {
		c := s.Connect()
		subscribeToTestModel(t, s, c)

		// Send delete event
		s.ResourceEvent("test.model", "delete", nil)

		// Validate the delete and unsubscribe event is sent to client
		c.GetEvent(t).Equals(t, "test.model.delete", nil)
		c.GetEvent(t).Equals(t, "test.model.unsubscribe", mock.UnsubscribeReasonDeleted)
	})
}

func TestDeleteEvent_OnCollection_SentToClient(t *testing.T) {
	runTest(t, func(s *Session) {
		c := s.Connect()
		subscribeToTestCollection(t, s, c)

		// Send delete event
		s.ResourceEvent("test.collection", "delete", nil)

		// Validate the delete event is sent to client
		c.GetEvent(t).Equals(t, "test.collection.delete", nil)
		c.GetEvent(t).Equals(t, "test.collection.unsubscribe", mock.UnsubscribeReasonDeleted)
	})
}

// Test the event order emitted when a model is deleted before it is removed
// from a collection that references it. This mirrors the observed production
// sequence: model.delete, model.unsubscribe, collection.remove.
func TestDeleteEventBeforeCollectionRemove_IsSentToClient(t *testing.T) {
	runTest(t, func(s *Session) {
		model := resourceData("test.model")
		collection := resourceData("test.collection.model")
		c := s.Connect()

		// Subscribe to a collection containing a model reference.
		creq := c.Request("subscribe.test.collection.model", nil)
		mreqs := s.GetParallelRequests(t, 2)
		mreqs.GetRequest(t, "get.test.collection.model").RespondSuccess(json.RawMessage(`{"collection":` + collection + `}`))
		mreqs.GetRequest(t, "access.test.collection.model").RespondSuccess(json.RawMessage(`{"get":true}`))
		s.GetRequest(t).AssertSubject(t, "get.test.model").RespondSuccess(json.RawMessage(`{"model":` + model + `}`))
		creq.GetResponse(t).AssertResult(t, json.RawMessage(`{"models":{"test.model":`+model+`},"collections":{"test.collection.model":`+collection+`}}`))
		// The deleted model is also directly subscribed, as in the observed
		// sequence where Resgate sends its unsubscribe event after delete.
		subscribeToCachedResource(t, s, c, "test.model")

		// Delete the referenced model, then remove it from the collection.
		s.ResourceEvent("test.model", "delete", nil)
		c.GetEvent(t).Equals(t, "test.model.delete", nil)
		c.GetEvent(t).Equals(t, "test.model.unsubscribe", mock.UnsubscribeReasonDeleted)

		s.ResourceEvent("test.collection.model", "remove", json.RawMessage(`{"idx":0}`))
		c.GetEvent(t).Equals(t, "test.collection.model.remove", json.RawMessage(`{"idx":0}`))
	})
}

func TestDeleteEvent_AndCustomEventOnModel_CustomEventNotSentToClient(t *testing.T) {
	runTest(t, func(s *Session) {
		c := s.Connect()
		subscribeToTestModel(t, s, c)
		// Send delete event
		s.ResourceEvent("test.model", "delete", nil)
		c.GetEvent(t).Equals(t, "test.model.delete", nil)
		c.GetEvent(t).Equals(t, "test.model.unsubscribe", mock.UnsubscribeReasonDeleted)
		// Send custom event on model and validate no event
		s.ResourceEvent("test.model", "custom", common.CustomEvent())
		c.AssertNoEvent(t, "test.model")
	})
}

func TestDeleteEvent_AndCustomEventOnCollection_CustomEventNotSentToClient(t *testing.T) {
	runTest(t, func(s *Session) {
		c := s.Connect()
		subscribeToTestCollection(t, s, c)
		// Send delete event
		s.ResourceEvent("test.collection", "delete", nil)
		c.GetEvent(t).Equals(t, "test.collection.delete", nil)
		c.GetEvent(t).Equals(t, "test.collection.unsubscribe", mock.UnsubscribeReasonDeleted)
		// Send custom event on collection and validate no event
		s.ResourceEvent("test.collection", "custom", common.CustomEvent())
		c.AssertNoEvent(t, "test.collection")
	})
}

func TestDeleteEvent_PriorToGetResponse_IsDiscarded(t *testing.T) {
	runTest(t, func(s *Session) {
		model := resourceData("test.model")
		c := s.Connect()

		// Send subscribe request
		creq := c.Request("subscribe.test.model", nil)
		// Wait for get and access request
		mreqs := s.GetParallelRequests(t, 2)
		// Send delete event
		s.ResourceEvent("test.model", "delete", nil)
		// Respond to get and access request
		mreqs.GetRequest(t, "get.test.model").RespondSuccess(json.RawMessage(`{"model":` + model + `}`))
		mreqs.GetRequest(t, "access.test.model").RespondSuccess(json.RawMessage(`{"get":true}`))
		// Validate client response and validate
		creq.GetResponse(t)
		c.AssertNoEvent(t, "test.model")
		// Send event on model and validate it is sent
		s.ResourceEvent("test.model", "custom", common.CustomEvent())
		c.GetEvent(t).Equals(t, "test.model.custom", common.CustomEvent())
	})
}

func TestDeleteEvent_FollowedBySubscribe_IsNotCached(t *testing.T) {
	runTest(t, func(s *Session) {
		c1 := s.Connect()
		c2 := s.Connect()

		// Subscribe with first client
		subscribeToTestModel(t, s, c1)
		// Send delete event
		s.ResourceEvent("test.model", "delete", nil)
		// Validate the delete event is sent to client
		c1.GetEvent(t).Equals(t, "test.model.delete", nil)
		c1.GetEvent(t).Equals(t, "test.model.unsubscribe", mock.UnsubscribeReasonDeleted)

		// Subscribe with second client
		subscribeToTestModel(t, s, c2)
		// Send custom event
		s.ResourceEvent("test.model", "custom", common.CustomEvent())
		c1.AssertNoEvent(t, "test.model")
		c2.GetEvent(t).Equals(t, "test.model.custom", common.CustomEvent())
	})
}

func TestDeleteEvent_FollowedByResubscribe_IsNotCached(t *testing.T) {
	runTest(t, func(s *Session) {
		c := s.Connect()

		// Subscribe with first client
		subscribeToTestModel(t, s, c)
		// Send delete event
		s.ResourceEvent("test.model", "delete", nil)
		// Validate the delete event is sent to client
		c.GetEvent(t).Equals(t, "test.model.delete", nil)
		c.GetEvent(t).Equals(t, "test.model.unsubscribe", mock.UnsubscribeReasonDeleted)
		// Send custom event and assert event not sent to client
		s.ResourceEvent("test.model", "custom", common.CustomEvent())
		c.AssertNoEvent(t, "test.model")
		// Resubscribe
		subscribeToTestModel(t, s, c)
		// Send custom event and assert event is sent to client
		s.ResourceEvent("test.model", "custom", common.CustomEvent())
		c.GetEvent(t).Equals(t, "test.model.custom", common.CustomEvent())
	})
}

func TestDeleteEvent_OnModelQueuedForEviction_DoesNothing(t *testing.T) {
	runTest(t, func(s *Session) {
		c := s.Connect()
		subscribeToTestModel(t, s, c)

		// Unsubscribe to resource
		c.Request("unsubscribe.test.model", nil).GetResponse(t)

		// Send delete event
		s.ResourceEvent("test.model", "delete", nil)

		// Validate the delete event is sent to client
		c.AssertNoEvent(t, "test.model")
	})
}

func TestDeleteEvent_OnCollectionQueuedForEviction_DoesNothing(t *testing.T) {
	runTest(t, func(s *Session) {
		c := s.Connect()
		subscribeToTestCollection(t, s, c)

		// Unsubscribe to resource
		c.Request("unsubscribe.test.collection", nil).GetResponse(t)

		// Send delete event
		s.ResourceEvent("test.collection", "delete", nil)

		// Validate the delete event is sent to client
		c.AssertNoEvent(t, "test.collection")
	})
}
