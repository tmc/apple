"""Generate a deterministic pointwise convolution and ReLU with coremltools 9.0."""
import sys

import coremltools as ct
import numpy as np
from coremltools.converters.mil import Builder as mb


channels, spatial = 128, 512
weights = np.empty((channels, channels, 1, 1), dtype=np.float32)
for c in range(channels):
    for k in range(channels):
        weights[c, k, 0, 0] = ((c * 3 + k * 7 + c * k) % 5 - 2) / 64


@mb.program(input_specs=[mb.TensorSpec(shape=(1, channels, 1, spatial))],
            opset_version=ct.target.iOS18)
def conv_relu(x):
    return mb.relu(x=mb.conv(x=x, weight=weights, pad_type="valid"), name="y")


ct.convert(conv_relu, convert_to="mlprogram", minimum_deployment_target=ct.target.iOS18,
           compute_precision=ct.precision.FLOAT16, skip_model_load=True).save(sys.argv[1])
