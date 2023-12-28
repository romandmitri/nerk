package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/modules/network/network_type"
	"nerk-core/src/modules/runners/mnist_v2"
)

func ApiNetworkClassify(ctx *u_ctxtype_api.Context) {

	inType := ctx.RequestValueString("runner")
	inInput := ctx.RequestValueString("input") // base64 image/png

	if inType == nil {
		ctx.Fail("Missing [runner] key!")
		return
	}

	networkType := network_type.RunnerType(*inType)
	if !networkType.IsValid() {
		ctx.Fail(fmt.Sprintf("Network [%s] is NOT valid!", networkType))
		return
	}

	if inInput == nil {
		ctx.Fail("Missing [input] key!")
		return
	}

	runner := Runner(ctx, networkType)

	// TODO: reidenzon - Make this abstract!
	r, ok := runner.(*mnist_v2.Runner)
	if !ok {
		ctx.Fail("Could NOT cast runner.")
		return
	}

	encoder := &mnist_v2.EncoderBase64{}
	instance := encoder.Encode(*inInput)

	r.Network.ApplyInstance(instance)
	r.Network.Print()
	//r.Network.LayerInput.Print()
	//r.Network.LayerTruth.Print()

	ctx.Response.Data["label"] = u_json.Encode(instance.Result.LabelOutput)

}
