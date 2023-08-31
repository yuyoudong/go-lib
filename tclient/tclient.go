package tclient

import (
	"reflect"
	"strconv"
	"devops.aishu.cn/AISHUDevOps/AnyShareFamily/_git/go-lib/thrift"
)

func NewTClient(newFunc interface{}, clientPtrPtr interface{}, ip string, port int) (err error) {
	socket, err := thrift.NewTSocket(ip + ":" + strconv.Itoa(port))
	if err != nil {
		return
	}
	transport := thrift.NewTBufferedTransport(socket, 8192)
	err = transport.Open()
	if err != nil {
		return
	}
	protocolFactory := thrift.NewTBinaryProtocolFactoryDefault()
	argsV := make([]reflect.Value, 2, 2)
	argsV[0] = reflect.ValueOf(transport)
	argsV[1] = reflect.ValueOf(protocolFactory)
	newFuncV := reflect.ValueOf(newFunc)
	clientV := newFuncV.Call(argsV)
	reflect.ValueOf(clientPtrPtr).Elem().Set(clientV[0])
	return
}
