package model

import "testing"

func TestAttachmentPath(t *testing.T) {
	const id = "893aed7f-c139-4828-89ff-b8cdcf14dc13"
	if _, err := AttachmentPath(id); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "../" + id, id + ".pdf", id + "/..", "C:\\uploads\\" + id} {
		if _, err := AttachmentPath(bad); err == nil {
			t.Errorf("accepted invalid path %q", bad)
		}
	}
}

func TestAttachmentAnswers(t *testing.T) {
	const children = `[
      {"id":1,"children":[
        {"id":1,"type":"choice","choices":[{"label":"作品","reveal":2}]},
        {"id":2,"type":"choice-depart","choices":{"7":2}},
        {"id":3,"type":"attachment","optional":true}]},
      {"id":2,"next":1,"children":[{"id":4,"type":"attachment"}]}
    ]`
	for _, tc := range []struct {
		content string
		want    error
	}{
		{`{}`, nil},
		{`{"1":"作品"}`, ErrRequiredAttachment},
		{`{"2":["7"]}`, ErrRequiredAttachment},
		{`{"3":{"id":"../x","name":"a.pdf"}}`, ErrInvalidAttachment},
		{`{"1":["作品"],"4":{"id":"893aed7f-c139-4828-89ff-b8cdcf14dc13","name":"作品.pdf"}}`, nil},
	} {
		if _, err := attachmentAnswers(children, tc.content); err != tc.want {
			t.Errorf("%s: got %v, want %v", tc.content, err, tc.want)
		}
	}
}
