package main
import("context";"log";"net";"sync";"google.golang.org/grpc";"google.golang.org/grpc/codes";"google.golang.org/grpc/status";"github.com/BalaK-Dev/go-grpc-backend/pb")
type server struct{pb.UnimplementedInventoryServer; mu sync.Mutex; stock map[string]int32}
func(s *server) Reserve(ctx context.Context,r *pb.Reservation)(*pb.Stock,error){
if r.Quantity<=0{return nil,status.Error(codes.InvalidArgument,"positive quantity required")}
s.mu.Lock();defer s.mu.Unlock()
if s.stock[r.Sku]<r.Quantity{return nil,status.Error(codes.FailedPrecondition,"insufficient stock")}
s.stock[r.Sku]-=r.Quantity;return &pb.Stock{Remaining:s.stock[r.Sku]},nil}
func main(){l,e:=net.Listen("tcp",":50051");if e!=nil{log.Fatal(e)};g:=grpc.NewServer();pb.RegisterInventoryServer(g,&server{stock:map[string]int32{"demo":100}});log.Fatal(g.Serve(l))}
