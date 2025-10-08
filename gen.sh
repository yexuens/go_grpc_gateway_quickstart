protoc -I . \
    -I ./third_party/googleapis \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
    \
    --openapiv2_out docs/ \
    --openapiv2_opt logtostderr=true,allow_merge=true,merge_file_name=learn_grpc \
    \
    proto/service.proto