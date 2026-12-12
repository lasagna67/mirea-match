package writepump

import pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"

// Run sends queued events in order. Only this pump calls stream.Send.
func Run(stream pb.ChatService_ConnectServer, send <-chan *pb.ConnectResponse) error {
	for {
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case event, open := <-send:
			if !open {
				return nil
			}
			if err := stream.Send(event); err != nil {
				return err
			}
		}
	}
}
