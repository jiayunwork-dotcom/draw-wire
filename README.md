# draw-wire

`draw-wire` computes the drawing stress of round wire pulled through a die,
using the Sachs upper-bound model with true (logarithmic) strain. You supply a
case file with the entry and exit diameters, the material flow stress, the die
semi-angle, and the friction coefficient; the tool reports the true strain, the
drawing stress, the load ratio against the flow stress, and whether the wire can
be drawn without breaking.

The model is a single-pass stress核算 for cold drawing of round wire. It is not
a production scheduling system and does not optimise die sets or plant orders.

## Background

A drawing pass reduces a wire from an entry diameter `d0` to an exit diameter
`d1`. The homogeneous true strain is

    epsilon = 2 * ln(d0 / d1)

and the ideal (frictionless) deformation work per unit volume is `sigma_y *
epsilon`, where `sigma_y` is the flow stress.

With die friction the Sachs upper-bound drawing stress is

    sigma_d = sigma_y * (1 + B) / B * (1 - (d1 / d0)^(2B))
    B = mu / tan(alpha)

where `mu` is the friction coefficient and `alpha` the die semi-angle. The
drawing stress must stay below the flow stress; once `sigma_d >= sigma_y` the die
cannot pull the wire through and the wire breaks.

The model is monotonic in the expected directions:

- reducing `d1` further raises both strain and drawing stress;
- raising the friction coefficient raises the drawing stress;
- raising the die angle (weaker friction term) lowers the drawing stress.

Equal entry and exit diameters mean no reduction, so the strain and the drawing
stress are exactly zero.

## Usage

The CLI exposes a single subcommand, `stress`, which loads a JSON case and prints
the per-pass results:

    draw-wire stress example/cu-awg.json

Output (one row per pass):

    material: Cu-ETP annealed wire
    pass        strain        sigma_d      ratio     factor  verdict
    1           0.4463          41.54     0.5934      1.685     SAFE
    verdict: SAFE

A machine-readable JSON report is available with the `-json` flag:

    draw-wire stress -json example/cu-awg.json

### Case file format

The case file is a JSON document. Field names use下划线命名:

```json
{
  "material": "Cu-ETP annealed wire",
  "flow_stress": 70.0,
  "die_angle_deg": 6.0,
  "friction": 0.05,
  "passes": [
    { "entry_diameter": 2.0, "exit_diameter": 1.6 }
  ]
}
```

- `flow_stress` — material flow (yield) stress in MPa, must be positive.
- `die_angle_deg` — die semi-angle in degrees, must be positive.
- `friction` — friction coefficient `mu`, must not be negative.
- `passes` — one or more reductions; each pass needs a positive entry diameter
  and an exit diameter not larger than the entry diameter.

Invalid input (non-positive diameters, exit larger than entry, non-positive flow
stress, non-positive die angle, negative friction) is reported on stderr with a
non-zero exit code. A drawing stress at or above the flow stress is reported as a
break rather than silently passing.

## Multi-pass schedules

Several passes can be listed in `passes`. Each pass is evaluated independently
with the same material and die conditions; the cumulative reduction and strain
across the schedule are reported by the summary helpers. The true strain
accumulates as `2 * ln(d0_first / d1_last)`, which is the sum of the per-pass
true strains — not the sum of the simplified linear `(d0 - d1) / d0` strains.

## Build and test

    go build ./...
    go test ./...

The project requires Go 1.21 or later and uses only the standard library.

## License

See LICENSE.
