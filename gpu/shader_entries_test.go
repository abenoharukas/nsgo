package gpu_test

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

func TestWGSLComputeEntryPointReadback(t *testing.T) {
	mod := gpu.MustCompileWGSL(`
@group(0) @binding(0) var<storage, read_write> output: array<u32>;
fn write(i: u32, n: u32) { output[i] = n; }
@compute @workgroup_size(1) fn first() { write(0u, 1u); }
@compute @workgroup_size(2) fn second(@builtin(global_invocation_id) id: vec3u) {
  write(id.x, 2u);
}
`)
	for _, tc := range []struct {
		name, entry string
		want        [2]uint32
	}{
		{"second", "second", [2]uint32{2, 2}},
		{"first", "first", [2]uint32{1, 0}},
		{"default", "", [2]uint32{1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sr := gpu.NewSoftwareRenderer(1, 1, gpu.FormatUndefined)
			defer sr.Close()
			dev := sr.Device()
			out, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage | gpu.UsageCopySrc,
				Data:  packUint32s(0, 0),
			})
			if err != nil {
				t.Fatal(err)
			}
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{
				Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer,
			}})
			if err != nil {
				t.Fatal(err)
			}
			group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: out}})
			if err != nil {
				t.Fatal(err)
			}
			pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
				Compute: gpu.ShaderStage{Module: mod, EntryPoint: tc.entry},
				Layouts: []*gpu.BindGroupLayout{layout},
			})
			if err != nil {
				t.Fatal(err)
			}
			enc := dev.BeginEncoder()
			pass := enc.BeginComputePass()
			pass.SetPipeline(pipe)
			pass.SetBindGroup(0, group)
			if err := pass.Dispatch(1, 1, 1); err != nil {
				t.Fatal(err)
			}
			pass.End()
			dev.Submit(enc.Finish())
			if err := sr.LastError(); err != nil {
				t.Fatal(err)
			}
			var got []byte
			dev.ReadBuffer(out, 0, 8, func(data []byte, err error) {
				if err != nil {
					t.Fatal(err)
				}
				got = data
			})
			if len(got) != 8 {
				t.Fatalf("read %d bytes, want 8", len(got))
			}
			if vals := [2]uint32{binary.LittleEndian.Uint32(got), binary.LittleEndian.Uint32(got[4:])}; vals != tc.want {
				t.Errorf("dispatch wrote %v, want %v", vals, tc.want)
			}
		})
	}
}

func TestWGSLComputeBitwiseComplementReadback(t *testing.T) {
	mod := gpu.MustCompileWGSL(`
struct Values {
  signed_vec: vec4i,
  unsigned_vec: vec4u,
  signed_scalar: i32,
  unsigned_scalar: u32,
  signed_float: f32,
  unsigned_float: f32,
}
@group(0) @binding(0) var<storage, read_write> values: Values;
@compute @workgroup_size(1) fn main() {
  let signed_result = ~values.signed_vec;
  let unsigned_result = ~values.unsigned_vec;
  values.signed_vec = signed_result;
  values.unsigned_vec = unsigned_result;
  values.signed_scalar = ~values.signed_scalar;
  values.unsigned_scalar = ~values.unsigned_scalar;
  values.signed_float = vec4f(signed_result).y;
  values.unsigned_float = vec4f(unsigned_result).x;
}
`)
	sr := gpu.NewSoftwareRenderer(1, 1, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()
	out, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageStorage | gpu.UsageCopySrc,
		Data: packUint32s(
			0x80000000, 0x7fffffff, 0, 0xfffffffe,
			0, 0xffffffff, 0x80000000, 0x01234567,
			0xffffff80, 0x0000ffff, 0, 0,
		),
	})
	if err != nil {
		t.Fatal(err)
	}
	layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{
		Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer,
	}})
	if err != nil {
		t.Fatal(err)
	}
	group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: out}})
	if err != nil {
		t.Fatal(err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: mod, EntryPoint: "main"},
		Layouts: []*gpu.BindGroupLayout{layout},
	})
	if err != nil {
		t.Fatal(err)
	}
	enc := dev.BeginEncoder()
	pass := enc.BeginComputePass()
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, group)
	if err := pass.Dispatch(1, 1, 1); err != nil {
		t.Fatal(err)
	}
	pass.End()
	dev.Submit(enc.Finish())
	if err := sr.LastError(); err != nil {
		t.Fatal(err)
	}
	want := [...]uint32{
		0x7fffffff, 0x80000000, 0xffffffff, 1,
		0xffffffff, 0, 0x7fffffff, 0xfedcba98,
		127, 0xffff0000, math.Float32bits(-2147483648), math.Float32bits(4294967295),
	}
	var got []byte
	dev.ReadBuffer(out, 0, uint64(len(want)*4), func(data []byte, err error) {
		if err != nil {
			t.Fatal(err)
		}
		got = data
	})
	if len(got) != len(want)*4 {
		t.Fatalf("read %d bytes, want %d", len(got), len(want)*4)
	}
	for i, w := range want {
		if v := binary.LittleEndian.Uint32(got[i*4:]); v != w {
			t.Errorf("word %d = %#08x, want %#08x", i, v, w)
		}
	}
}

func TestWGSLComputeEntryPointValidation(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(1, 1, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()
	mod := gpu.MustCompileWGSL(fmt.Sprintf(`
@compute @workgroup_size(1) fn first() {}
@compute @workgroup_size(%d) fn too_wide() {}
`, dev.Limits().MaxComputeWorkgroupSizeX+1))
	for _, tc := range []struct{ entry, want string }{
		{"unknown", "valid @compute shader stage"},
		{"too_wide", "workgroup_size.x"},
	} {
		t.Run(tc.entry, func(t *testing.T) {
			_, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
				Compute: gpu.ShaderStage{Module: mod, EntryPoint: tc.entry},
			})
			if !errors.Is(err, gpu.ErrInvalidDescriptor) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("CreateComputePipeline error = %v, want ErrInvalidDescriptor mentioning %q", err, tc.want)
			}
		})
	}
}

const multiRenderEntriesWGSL = `
struct FirstOut {
  @builtin(position) pos: vec4f,
  @location(0) a: f32,
  @location(1) b: f32,
}
struct SecondOut {
  @builtin(position) pos: vec4f,
  @location(1) b: f32,
  @location(0) a: f32,
}
fn position(i: u32) -> vec4f {
  let points = array<vec2f, 3>(vec2f(-1, -1), vec2f(3, -1), vec2f(-1, 3));
  return vec4f(points[i], 0, 1);
}
@vertex fn vs_first(@builtin(vertex_index) i: u32) -> FirstOut {
  return FirstOut(position(i), 1, 0);
}
@vertex fn vs_second(@builtin(vertex_index) i: u32) -> SecondOut {
  return SecondOut(position(i), 1, 0);
}
@fragment fn fs_first(@location(0) a: f32, @location(1) b: f32) -> @location(0) vec4f {
  return vec4f(a, b, 0, 1);
}
@fragment fn fs_second(@location(1) b: f32) -> @location(0) vec4f {
  return vec4f(b, 0, 1, 1);
}
`

func TestWGSLRenderEntryPointReadback(t *testing.T) {
	mod := gpu.MustCompileWGSL(multiRenderEntriesWGSL)
	other := gpu.MustCompileWGSL(multiRenderEntriesWGSL)
	sr := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()
	cache := gpu.NewMemoryPipelineCache()
	dev.SetPipelineCache(cache)
	var secondKey string
	for _, tc := range []struct {
		name, vs, fs string
		fragModule   *gpu.ShaderModule
		want         color.RGBA
	}{
		{"both second", "vs_second", "fs_second", mod, color.RGBA{R: 255, B: 255, A: 255}},
		{"second vertex", "vs_second", "", mod, color.RGBA{G: 255, A: 255}},
		{"second fragment", "", "fs_second", mod, color.RGBA{B: 255, A: 255}},
		{"both first", "vs_first", "fs_first", mod, color.RGBA{R: 255, A: 255}},
		{"both default", "", "", mod, color.RGBA{R: 255, A: 255}},
		{"separately compiled", "vs_second", "fs_second", other, color.RGBA{R: 255, B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
				Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: tc.vs},
				Fragment: gpu.ShaderStage{Module: tc.fragModule, EntryPoint: tc.fs},
				Targets:  []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer pipe.Close()
			switch tc.name {
			case "both second":
				secondKey = pipe.CacheKey()
			case "separately compiled":
				if got := pipe.CacheKey(); got != secondKey || cache.CacheStats().Hits != 1 {
					t.Errorf("same source and entries did not reuse cached pipeline: key = %q, want %q, stats = %+v", got, secondKey, cache.CacheStats())
				}
			default:
				if pipe.CacheKey() == secondKey {
					t.Error("different shader entry selection shares the second pair's cache key")
				}
			}
			enc := dev.BeginEncoder()
			pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{
				LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore,
			}}})
			pass.SetPipeline(pipe)
			pass.Draw(3, 0)
			pass.End()
			dev.Submit(enc.Finish())
			if err := sr.LastError(); err != nil {
				t.Fatal(err)
			}
			if got := sr.Image().RGBAAt(4, 4); got != tc.want {
				t.Errorf("center pixel = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWGSLRenderEntryPointValidation(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(1, 1, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()
	mod := gpu.MustCompileWGSL(multiRenderEntriesWGSL + `
@fragment fn fs_missing(@location(2) c: f32) -> @location(0) vec4f {
  return vec4f(c, 0, 0, 1);
}
`)
	for _, tc := range []struct {
		vs, fs string
		want   error
	}{
		{"unknown", "", gpu.ErrInvalidDescriptor},
		{"", "unknown", gpu.ErrInvalidDescriptor},
		{"fs_second", "", gpu.ErrInvalidDescriptor},
		{"", "vs_second", gpu.ErrInvalidDescriptor},
		{"vs_second", "fs_missing", gpu.ErrShaderCompile},
	} {
		t.Run(tc.vs+"/"+tc.fs, func(t *testing.T) {
			_, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
				Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: tc.vs},
				Fragment: gpu.ShaderStage{Module: mod, EntryPoint: tc.fs},
				Targets:  []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
			})
			if !errors.Is(err, tc.want) {
				t.Errorf("CreatePipeline error = %v, want %v", err, tc.want)
			}
		})
	}
}
