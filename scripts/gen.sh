protoc -I . \
    -I ./third_party/googleapis \
    \
    --go_out=./proto/gen --go_opt=paths=source_relative \
    --go-grpc_out=./proto/gen --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=./proto/gen --grpc-gateway_opt=paths=source_relative \
    \
    --openapiv2_out=./proto/docs/ \
    --openapiv2_opt logtostderr=true,allow_merge=true,merge_file_name=learn_grpc \
    \
    proto/service.proto