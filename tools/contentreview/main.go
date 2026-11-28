// Command contentreview supports the AI review pass of the content pipeline: it prints the cards of one
// bucket together with the bucket's fact brief in a compact form for a reviewing agent, and records the
// agent's verdicts (ok or flag, with a note) into the bucket's review file under content/reviews/.
//
//	go run ./contentreview print  ../content vietnam_north/1945-1975
//	go run ./contentreview record ../content vietnam_north/1945-1975 <card> ok|flag ["note"]
//
// The bucket "unbucketed" holds the cards that follow no brief. An AI ok moves a draft card to checked and
// an AI flag moves a checked card back to draft; only a human approval (the review page) makes it reviewed.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"cestlavie/server/content"
	"cestlavie/server/content/review"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, w io.Writer) error {
	const usage = "usage: contentreview print <content dir> <bucket> | record <content dir> <bucket> <card> ok|flag [note] | approve-all <content dir>"
	if len(args) == 2 && args[0] == "approve-all" {
		return approveAll(args[1], w)
	}
	if len(args) < 3 {
		return errors.New(usage)
	}
	cmd, dir, bucket := args[0], args[1], args[2]
	if !review.ValidBucket(bucket) {
		return fmt.Errorf("invalid bucket %q (want <territory>/<period> or %s)", bucket, review.Unbucketed)
	}
	switch {
	case cmd == "print" && len(args) == 3:
		var b strings.Builder
		if err := review.Print(dir, bucket, &b); err != nil {
			return err
		}
		_, err := io.WriteString(w, b.String())
		return err
	case cmd == "record" && len(args) >= 5:
		card, err := review.Find(dir, args[3])
		if err != nil {
			return err
		}
		if card.Bucket != bucket {
			return fmt.Errorf("card %q is in bucket %q, not %q", card.Key, card.Bucket, bucket)
		}
		v := review.Verdict{Card: card.Key, By: "ai", Verdict: args[4], Note: strings.Join(args[5:], " ")}
		if err := review.Record(dir, bucket, v); err != nil {
			return err
		}
		// The AI pass moves a draft to checked on ok and a checked card back to draft on flag; it never
		// touches a card a human has reviewed.
		next := card.Status
		switch {
		case v.Verdict == "ok" && card.Status == content.StatusDraft:
			next = content.StatusChecked
		case v.Verdict == "flag" && card.Status == content.StatusChecked:
			next = content.StatusDraft
		}
		if next != card.Status {
			if err := review.SetStatus(dir, card.Key, next); err != nil {
				return err
			}
		}
		fmt.Fprintf(w, "recorded %s %s in reviews/%s.yml (status %s)\n", v.Card, v.Verdict, bucket, next)
		return nil
	}
	return errors.New(usage)
}

func approveAll(dir string, w io.Writer) error {
	cards, err := review.List(dir)
	if err != nil {
		return err
	}
	statuses := map[string]string{}
	byBucket := map[string][]review.Verdict{}
	var buckets []string
	for _, c := range cards {
		if c.Status == content.StatusReviewed {
			continue
		}
		if _, ok := byBucket[c.Bucket]; !ok {
			buckets = append(buckets, c.Bucket)
		}
		byBucket[c.Bucket] = append(byBucket[c.Bucket], review.Verdict{Card: c.Key, By: "human", Verdict: "ok"})
		statuses[c.Key] = content.StatusReviewed
	}
	if len(statuses) == 0 {
		fmt.Fprintf(w, "all %d cards already reviewed\n", len(cards))
		return nil
	}
	for _, bucket := range buckets {
		if err := review.RecordMany(dir, bucket, byBucket[bucket]); err != nil {
			return err
		}
	}
	if err := review.SetStatuses(dir, statuses); err != nil {
		return err
	}
	fmt.Fprintf(w, "approved %d cards (%d total reviewed)\n", len(statuses), len(cards))
	return nil
}
