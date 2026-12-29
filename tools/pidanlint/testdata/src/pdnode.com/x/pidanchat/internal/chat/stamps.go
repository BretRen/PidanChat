package chat

import pb "ganigeorgiev.com/pocketbase/pocketbase/tools/types"

func stamp() string {
	return pb.NowDateTime().String() // want "PC005"
}
