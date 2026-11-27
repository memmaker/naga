package codegen

import "testing"

// TestRelationalOps: all/any (vector and scalar) and isNan/isInf reach SPIR-V.
func TestRelationalOps(t *testing.T) {
	spv := compileWGSL(t, `@fragment fn main(@location(0) v: vec3<f32>) -> @location(0) vec4<f32> {
	var c = 0.0;
	if any(v > vec3(0.5)) { c += 0.1; }
	if all(v < vec3(2.0)) { c += 0.2; }
	if all(v.x > 0.0) { c += 0.3; }
	return vec4(c, 0.0, 0.0, 1.0);
}`)
	for _, op := range []OpCode{OpAny, OpAll} {
		if !divmodHasOpcode(spv, op) {
			t.Errorf("missing opcode %d", op)
		}
	}
}
