package rpc

import (
	"context"

	"connectrpc.com/connect"

	pb "cestlavie/server/gen/cestlavie/v1"
)

// GetHelpLines returns the help lines of a Territory (then the general ones) and the heavy tags beside whose
// lines the client shows the box (content/helplines.yml and content/safety.yml). It is public: the data is static
// and a player in a hard moment must not need an account to read it. An entry with neither a number nor a url
// is left out.
func (s *Service) GetHelpLines(_ context.Context, req *connect.Request[pb.GetHelpLinesRequest]) (*connect.Response[pb.GetHelpLinesResponse], error) {
	out := &pb.GetHelpLinesResponse{ShowFor: append([]string{}, s.c.Safety.ShowHelpFor...), HideInShares: append([]string{}, s.c.Safety.HideInShares...)}
	for _, l := range s.c.Help.For(req.Msg.Territory) {
		if l.Number == "" && l.URL == "" {
			continue
		}
		out.Lines = append(out.Lines, &pb.HelpLine{Name: l.Name, Number: l.Number, Url: l.URL, Note: l.Note})
	}
	return connect.NewResponse(out), nil
}
