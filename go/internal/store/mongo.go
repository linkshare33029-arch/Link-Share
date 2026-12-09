package store
import("context";"fmt";"time";"go.mongodb.org/mongo-driver/v2/mongo";"go.mongodb.org/mongo-driver/v2/mongo/options")
type Store struct{Client *mongo.Client;DB *mongo.Database}
func Connect(ctx context.Context,uri,name string)(*Store,error){c,cancel:=context.WithTimeout(ctx,20*time.Second);defer cancel();client,e:=mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(20*time.Second));if e!=nil{return nil,e};if e=client.Ping(c,nil);e!=nil{_=client.Disconnect(context.Background());return nil,fmt.Errorf("MongoDB ping: %w",e)};return &Store{Client:client,DB:client.Database(name)},nil}
func(s *Store)Ping(ctx context.Context)error{return s.Client.Ping(ctx,nil)}
func(s *Store)Close(ctx context.Context)error{return s.Client.Disconnect(ctx)}
