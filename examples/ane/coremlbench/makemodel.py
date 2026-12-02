"""Generate a deterministic pointwise convolution and ReLU with coremltools 9.0."""
import argparse

import coremltools as ct
import numpy as np
from coremltools.converters.mil import Builder as mb
from coremltools.converters.mil.mil import types


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("output")
parser.add_argument("--channels", type=int, default=128)
parser.add_argument("--spatial", type=int, default=512)
parser.add_argument("--fp16", action="store_true")
args = parser.parse_args()

channels, spatial = args.channels, args.spatial
weights = np.empty((channels, channels, 1, 1), dtype=np.float32)
for c in range(channels):
    for k in range(channels):
        weights[c, k, 0, 0] = ((c * 3 + k * 7 + c * k) % 5 - 2) / 64


@mb.program(input_specs=[mb.TensorSpec(shape=(1, channels, 1, spatial),
                                             dtype=types.fp16 if args.fp16 else types.fp32)],
            opset_version=ct.target.iOS18)
def conv_relu(x):
    return mb.relu(x=mb.conv(x=x, weight=weights.astype(np.float16) if args.fp16 else weights, pad_type="valid"), name="y")


dtype = np.float16 if args.fp16 else np.float32
ct.convert(conv_relu, convert_to="mlprogram", minimum_deployment_target=ct.target.iOS18,
           inputs=[ct.TensorType(name="x", shape=(1, channels, 1, spatial), dtype=dtype)],
           outputs=[ct.TensorType(dtype=dtype)],
           compute_precision=ct.precision.FLOAT16, skip_model_load=True).save(args.output)
