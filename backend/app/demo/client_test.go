package demo

import (
	"testing"

	"jongme/app/config"
	"jongme/app/fbbot"
)

func TestOAuthAndPagesAnswerWithTheDemoUserAndPage(t *testing.T) {
	fb := fbbot.FB{Client: NewClient()}

	token := fb.OauthWithCode("anything").Response["access_token"]
	if token != UserToken {
		t.Fatalf("access token = %v, want %v", token, UserToken)
	}
	if id := fb.GetUserInfo(UserToken).Response["id"]; id != UserID {
		t.Fatalf("user id = %v, want %v", id, UserID)
	}
	page := fb.GetPageToken(PageID, UserToken).Response
	if page["access_token"] != PageToken || page["id"] != PageID {
		t.Fatalf("page = %v", page)
	}
}

func TestBotMessagesLandInTheOutboxPerRecipient(t *testing.T) {
	client := NewClient()
	fb := fbbot.FB{Client: client}

	fb.SendTextMessage(CustomerPSID, PageToken, fbbot.NewTextMessage("hello"))
	quick := fbbot.NewQuickRepliesMessage("pick one")
	quick.AddQuickRepliesItems(fbbot.NewQuickRepliesText("A", `{"step_id":2}`))
	fb.SendQuickRepliesMessage(CustomerPSID, PageToken, quick)
	fb.SendTextMessage("someone-else", PageToken, fbbot.NewTextMessage("not for you"))

	msgs := client.Messages(CustomerPSID, 0)
	if len(msgs) != 2 {
		t.Fatalf("got %d messages for %s, want 2", len(msgs), CustomerPSID)
	}
	if msgs[0].Message["text"] != "hello" {
		t.Fatalf("first message = %v", msgs[0].Message)
	}
	if replies, _ := msgs[1].Message["quick_replies"].([]interface{}); len(replies) != 1 {
		t.Fatalf("quick replies = %v", msgs[1].Message["quick_replies"])
	}
	if later := client.Messages(CustomerPSID, msgs[1].Seq); len(later) != 0 {
		t.Fatalf("messages after the last seq = %v, want none", later)
	}
}

func TestGraphPathStripsHostAndVersion(t *testing.T) {
	cases := map[string]string{
		config.FacebookAPIEndpoint + "me/accounts?fields=id": "me/accounts?fields=id",
		config.FacebookAPIEndpoint + "/me/messenger_profile": "me/messenger_profile",
		"https://graph.facebook.com/oauth/access_token?x=1":  "oauth/access_token?x=1",
	}
	for in, want := range cases {
		if got := graphPath(in); got != want {
			t.Errorf("graphPath(%q) = %q, want %q", in, got, want)
		}
	}
}
