# Production routes by family

[Evidence and design decisions](../research/factory-routes.md) · [Campus dynamics](industrial.md)

Generated from the factory recipes by running `go run docs/dynamics/routes.go`. The first two variants are available on commissioning. The third needs engineering. Each column of times follows the same route. Durations are game minutes at full proficiency before delays, setups, automation or rework. Rounded inputs are purchased. Matching variant codes are required throughout. Every output goes through release inspection and staffed shipping.

## Pumps

| Station | Standard pump | High-duty pump | Marine pump |
|---|---:|---:|---:|
| Saw | 3 | 4 | 5 |
| Lathe | 3 | 4 | 5 |
| Grinder | 6 | 8 | 10 |
| Balancer | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Hydraulic test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Shaft stock"])
  p1(["Impeller"])
  p2(["Housing and bearings"])
  p3(["Seal and drive"])
  s0["Saw"]
  p0 --> s0
  s1["Lathe"]
  s0 --> s1
  s2["Grinder"]
  s1 --> s2
  s3["Balancer"]
  p1 --> s3
  s4["Assembly"]
  s3 --> s4
  s2 --> s4
  p2 --> s4
  p3 --> s4
  s5["Hydraulic test"]
  s4 --> s5
  s5 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Geared drives

| Station | Compact drive | Heavy drive | Offset drive |
|---|---:|---:|---:|
| Lathe | 3 | 4 | 5 |
| Grinder | 6 | 8 | 10 |
| Gear cutter | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Run stand | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Shaft blank"])
  p1(["Gear blank"])
  p2(["Housing and bearings"])
  p3(["Motor"])
  s0["Lathe"]
  p0 --> s0
  s1["Grinder"]
  s0 --> s1
  s2["Gear cutter"]
  p1 --> s2
  s3["Deburr"]
  s2 --> s3
  s4["Assembly"]
  s3 --> s4
  s1 --> s4
  p2 --> s4
  p3 --> s4
  s5["Run stand"]
  s4 --> s5
  s5 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Metal cabinets

| Station | Wall cabinet | Floor cabinet | Locker |
|---|---:|---:|---:|
| Shear | 3 | 4 | 5 |
| Punch | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Bender | 3 | 4 | 5 |
| Weld jig | 6 | 8 | 10 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Assembly | 6 | 8 | 10 |
| Test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Sheet"])
  p1(["Powder"])
  p2(["Hinges and lock"])
  s0["Shear"]
  p0 --> s0
  s1["Punch"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Bender"]
  s2 --> s3
  s4["Weld jig"]
  s3 --> s4
  s5["Coater"]
  s4 --> s5
  p1 --> s5
  s6["Cure oven"]
  s5 --> s6
  s7["Assembly"]
  s6 --> s7
  p2 --> s7
  s8["Test"]
  s7 --> s8
  s8 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Tool carts

| Station | Service cart | Mobile bench | Drawer tower |
|---|---:|---:|---:|
| Shear | 3 | 4 | 5 |
| Punch | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Bender | 3 | 4 | 5 |
| Weld jig | 6 | 8 | 10 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Assembly | 6 | 8 | 10 |
| Roll test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Sheet"])
  p1(["Powder"])
  p2(["Drawer kit"])
  p3(["Casters and hardware"])
  s0["Shear"]
  p0 --> s0
  s1["Punch"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Bender"]
  s2 --> s3
  s4["Weld jig"]
  s3 --> s4
  s5["Coater"]
  s4 --> s5
  p1 --> s5
  s6["Cure oven"]
  s5 --> s6
  s7["Assembly"]
  s6 --> s7
  p2 --> s7
  p3 --> s7
  s8["Roll test"]
  s7 --> s8
  s8 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Office furniture

| Station | Desk | Workstation | Corner desk |
|---|---:|---:|---:|
| Panel saw | 3 | 4 | 5 |
| Edge bander | 3 | 4 | 5 |
| Drill | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Board"])
  p1(["Edging"])
  p2(["Legs and fasteners"])
  s0["Panel saw"]
  p0 --> s0
  s1["Edge bander"]
  s0 --> s1
  p1 --> s1
  s2["Drill"]
  s1 --> s2
  s3["Assembly"]
  s2 --> s3
  p2 --> s3
  s4["Test"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Light fixtures

| Station | Strip light | Panel light | Cove light |
|---|---:|---:|---:|
| Press | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Wiring | 3 | 4 | 5 |
| Electrical test | 3 | 4 | 5 |
| Packer | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Finished sheet"])
  p1(["Light module and optics"])
  p2(["Driver"])
  s0["Press"]
  p0 --> s0
  s1["Deburr"]
  s0 --> s1
  s2["Assembly"]
  s1 --> s2
  p1 --> s2
  s3["Wiring"]
  s2 --> s3
  p2 --> s3
  s4["Electrical test"]
  s3 --> s4
  s5["Packer"]
  s4 --> s5
  s5 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Ventilation fans

| Station | Tabletop fan | Pedestal fan | Wall fan |
|---|---:|---:|---:|
| Press | 3 | 4 | 5 |
| Balancer | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Wiring | 3 | 4 | 5 |
| Electrical test | 3 | 4 | 5 |
| Run stand | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Wire mesh"])
  p1(["Rotor"])
  p2(["Motor and mount"])
  p3(["Cord kit"])
  s0["Press"]
  p0 --> s0
  s1["Balancer"]
  p1 --> s1
  s2["Assembly"]
  s1 --> s2
  s0 --> s2
  p2 --> s2
  s3["Wiring"]
  s2 --> s3
  p3 --> s3
  s4["Electrical test"]
  s3 --> s4
  s5["Run stand"]
  s4 --> s5
  s5 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Packing equipment

| Station | Sealer | Labeler | Batch coder |
|---|---:|---:|---:|
| Mill | 3 | 4 | 5 |
| Wiring | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Electrical test | 3 | 4 | 5 |
| Calibration | 6 | 8 | 10 |

```mermaid
flowchart TD
  p0(["Blank"])
  p1(["Controls"])
  p2(["Cable"])
  p3(["Process head and frame"])
  s0["Mill"]
  p0 --> s0
  s1["Wiring"]
  p1 --> s1
  p2 --> s1
  s2["Assembly"]
  s1 --> s2
  s0 --> s2
  p3 --> s2
  s3["Electrical test"]
  s2 --> s3
  s4["Calibration"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Bicycle wheels

| Station | Commuter wheel | Cargo wheel | Touring wheel |
|---|---:|---:|---:|
| Roller | 3 | 4 | 5 |
| Rim joiner | 3 | 4 | 5 |
| Drill | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Lacing | 3 | 4 | 5 |
| Truing | 3 | 4 | 5 |
| Tension gauge | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Rim extrusion"])
  p1(["Sleeve"])
  p2(["Hub"])
  p3(["Spokes and nipples"])
  s0["Roller"]
  p0 --> s0
  s1["Rim joiner"]
  s0 --> s1
  p1 --> s1
  s2["Drill"]
  s1 --> s2
  s3["Deburr"]
  s2 --> s3
  s4["Lacing"]
  s3 --> s4
  p2 --> s4
  p3 --> s4
  s5["Truing"]
  s4 --> s5
  s6["Tension gauge"]
  s5 --> s6
  s6 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Storage systems

| Station | Shelf | Bin rack | Tiered rack |
|---|---:|---:|---:|
| Saw | 3 | 4 | 5 |
| Rail punch | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Assembly | 6 | 8 | 10 |
| Fit gauge | 3 | 4 | 5 |
| Packer | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Formed rail"])
  p1(["Powder"])
  p2(["Brackets and shelves"])
  s0["Saw"]
  p0 --> s0
  s1["Rail punch"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Coater"]
  s2 --> s3
  p1 --> s3
  s4["Cure oven"]
  s3 --> s4
  s5["Assembly"]
  s4 --> s5
  p2 --> s5
  s6["Fit gauge"]
  s5 --> s6
  s7["Packer"]
  s6 --> s7
  s7 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Tents

| Station | Solo tent | Family tent | Vestibule tent |
|---|---:|---:|---:|
| Fabric cutter | 3 | 4 | 5 |
| Sewing | 6 | 8 | 10 |
| Pitch bay | 3 | 4 | 5 |
| Test | 3 | 4 | 5 |
| Packer | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Fabric"])
  p1(["Zips and sleeves"])
  p2(["Pole and line kit"])
  s0["Fabric cutter"]
  p0 --> s0
  s1["Sewing"]
  s0 --> s1
  p1 --> s1
  s2["Pitch bay"]
  s1 --> s2
  p2 --> s2
  s3["Test"]
  s2 --> s3
  s4["Packer"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Weight benches

| Station | Short weight bench | Long weight bench | Adjustable weight bench |
|---|---:|---:|---:|
| Saw | 3 | 4 | 5 |
| Drill | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Assembly | 6 | 8 | 10 |
| Lock test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Steel tube"])
  p1(["Powder"])
  p2(["Supports and feet"])
  p3(["Pad and mount kit"])
  s0["Saw"]
  p0 --> s0
  s1["Drill"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Coater"]
  s2 --> s3
  p1 --> s3
  s4["Cure oven"]
  s3 --> s4
  s5["Assembly"]
  s4 --> s5
  p2 --> s5
  p3 --> s5
  s6["Lock test"]
  s5 --> s6
  s6 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Bicycle frames

| Station | Short bicycle frame | Long bicycle frame | Custom bicycle frame |
|---|---:|---:|---:|
| Saw | 3 | 4 | 5 |
| Mill | 3 | 4 | 5 |
| Weld jig | 6 | 8 | 10 |
| Frame alignment | 3 | 4 | 5 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Fit gauge | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Steel tubes"])
  p1(["Dropouts and shell"])
  p2(["Powder"])
  s0["Saw"]
  p0 --> s0
  s1["Mill"]
  s0 --> s1
  s2["Weld jig"]
  s1 --> s2
  p1 --> s2
  s3["Frame alignment"]
  s2 --> s3
  s4["Coater"]
  s3 --> s4
  p2 --> s4
  s5["Cure oven"]
  s4 --> s5
  s6["Fit gauge"]
  s5 --> s6
  s6 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Camping tables

| Station | Compact camping table | Family camping table | Offset camping table |
|---|---:|---:|---:|
| Panel saw | 3 | 4 | 5 |
| Edge bander | 3 | 4 | 5 |
| Drill | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Lock test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Board"])
  p1(["Edging"])
  p2(["Folding frame and fittings"])
  s0["Panel saw"]
  p0 --> s0
  s1["Edge bander"]
  s0 --> s1
  p1 --> s1
  s2["Drill"]
  s1 --> s2
  s3["Assembly"]
  s2 --> s3
  p2 --> s3
  s4["Lock test"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Kitchen cabinets

| Station | Base cupboard | Tall cupboard | Pantry cupboard |
|---|---:|---:|---:|
| Panel saw | 3 | 4 | 5 |
| Edge bander | 3 | 4 | 5 |
| Drill | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Fit gauge | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Board"])
  p1(["Edging"])
  p2(["Fronts and hinges"])
  p3(["Fittings"])
  s0["Panel saw"]
  p0 --> s0
  s1["Edge bander"]
  s0 --> s1
  p1 --> s1
  s2["Drill"]
  s1 --> s2
  s3["Assembly"]
  s2 --> s3
  p2 --> s3
  p3 --> s3
  s4["Fit gauge"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Range hoods

| Station | Compact range hood | Wide range hood | Island hood |
|---|---:|---:|---:|
| Shear | 3 | 4 | 5 |
| Punch | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Bender | 3 | 4 | 5 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Assembly | 6 | 8 | 10 |
| Wiring | 3 | 4 | 5 |
| Electrical test | 3 | 4 | 5 |
| Run stand | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Sheet"])
  p1(["Powder"])
  p2(["Fan and filter"])
  p3(["Controls"])
  s0["Shear"]
  p0 --> s0
  s1["Punch"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Bender"]
  s2 --> s3
  s4["Coater"]
  s3 --> s4
  p1 --> s4
  s5["Cure oven"]
  s4 --> s5
  s6["Assembly"]
  s5 --> s6
  p2 --> s6
  s7["Wiring"]
  s6 --> s7
  p3 --> s7
  s8["Electrical test"]
  s7 --> s8
  s9["Run stand"]
  s8 --> s9
  s9 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Stools

| Station | Low stool | Bar stool | Swivel stool |
|---|---:|---:|---:|
| Fabric cutter | 3 | 4 | 5 |
| Upholstery | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Cover fabric"])
  p1(["Seat and foam"])
  p2(["Leg frame and fittings"])
  s0["Fabric cutter"]
  p0 --> s0
  s1["Upholstery"]
  s0 --> s1
  p1 --> s1
  s2["Assembly"]
  s1 --> s2
  p2 --> s2
  s3["Test"]
  s2 --> s3
  s3 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Mounting brackets

| Station | Short bracket | Long bracket | Channel bracket |
|---|---:|---:|---:|
| Shear | 3 | 4 | 5 |
| Punch | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Bender | 3 | 4 | 5 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Fit gauge | 3 | 4 | 5 |
| Packer | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Sheet"])
  p1(["Powder"])
  s0["Shear"]
  p0 --> s0
  s1["Punch"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Bender"]
  s2 --> s3
  s4["Coater"]
  s3 --> s4
  p1 --> s4
  s5["Cure oven"]
  s4 --> s5
  s6["Fit gauge"]
  s5 --> s6
  s7["Packer"]
  s6 --> s7
  s7 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Drill jigs

| Station | Compact drill jig | Long drill jig | Multi-hole jig |
|---|---:|---:|---:|
| Mill | 3 | 4 | 5 |
| Jig borer | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Bushing press | 3 | 4 | 5 |
| Fit gauge | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Tool plate"])
  p1(["Guide bushings"])
  s0["Mill"]
  p0 --> s0
  s1["Jig borer"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Bushing press"]
  s2 --> s3
  p1 --> s3
  s4["Fit gauge"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Roller conveyors

| Station | Short conveyor | Long conveyor | Close-pitch conveyor |
|---|---:|---:|---:|
| Saw | 3 | 4 | 5 |
| Drill | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Assembly | 6 | 8 | 10 |
| Roll test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Channel rails"])
  p1(["Roller sets"])
  p2(["Crossmembers and bolts"])
  s0["Saw"]
  p0 --> s0
  s1["Drill"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Assembly"]
  s2 --> s3
  p1 --> s3
  p2 --> s3
  s4["Roll test"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Toggle clamps

| Station | Mini toggle clamp | Large toggle clamp | Long-reach clamp |
|---|---:|---:|---:|
| Press | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Bender | 3 | 4 | 5 |
| Rivet press | 3 | 4 | 5 |
| Lock test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Sheet"])
  p1(["Links and spindle"])
  p2(["Pins"])
  s0["Press"]
  p0 --> s0
  s1["Deburr"]
  s0 --> s1
  s2["Bender"]
  s1 --> s2
  s3["Rivet press"]
  s2 --> s3
  p1 --> s3
  p2 --> s3
  s4["Lock test"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Shop stands

| Station | Low shop stand | High shop stand | Cradle stand |
|---|---:|---:|---:|
| Saw | 3 | 4 | 5 |
| Drill | 3 | 4 | 5 |
| Deburr | 3 | 4 | 5 |
| Weld jig | 6 | 8 | 10 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Assembly | 6 | 8 | 10 |
| Lock test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Steel tube"])
  p1(["Powder"])
  p2(["Adjustable head and lock"])
  s0["Saw"]
  p0 --> s0
  s1["Drill"]
  s0 --> s1
  s2["Deburr"]
  s1 --> s2
  s3["Weld jig"]
  s2 --> s3
  s4["Coater"]
  s3 --> s4
  p1 --> s4
  s5["Cure oven"]
  s4 --> s5
  s6["Assembly"]
  s5 --> s6
  p2 --> s6
  s7["Lock test"]
  s6 --> s7
  s7 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Radiators

| Station | Compact radiator | Large radiator | Towing radiator |
|---|---:|---:|---:|
| Assembly | 6 | 8 | 10 |
| Tank crimper | 3 | 4 | 5 |
| Leak test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Core"])
  p1(["Gaskets and tanks"])
  s0["Assembly"]
  p0 --> s0
  p1 --> s0
  s1["Tank crimper"]
  s0 --> s1
  s2["Leak test"]
  s1 --> s2
  s2 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Wire harnesses

| Station | Short harness | Long harness | Branch harness |
|---|---:|---:|---:|
| Wire stripper | 3 | 4 | 5 |
| Terminal crimper | 3 | 4 | 5 |
| Wiring | 3 | 4 | 5 |
| Circuit test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Wire"])
  p1(["Terminals"])
  p2(["Connector shells and wrap"])
  s0["Wire stripper"]
  p0 --> s0
  s1["Terminal crimper"]
  s0 --> s1
  p1 --> s1
  s2["Wiring"]
  s1 --> s2
  p2 --> s2
  s3["Circuit test"]
  s2 --> s3
  s3 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Exhaust sections

| Station | Short tailpipe | Long tailpipe | Offset tailpipe |
|---|---:|---:|---:|
| Saw | 3 | 4 | 5 |
| Tube bender | 3 | 4 | 5 |
| Weld jig | 6 | 8 | 10 |
| Leak test | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Exhaust tube"])
  p1(["Flange kit"])
  s0["Saw"]
  p0 --> s0
  s1["Tube bender"]
  s0 --> s1
  s2["Weld jig"]
  s1 --> s2
  p1 --> s2
  s3["Leak test"]
  s2 --> s3
  s3 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Tow hitches

| Station | Compact hitch | Wide hitch | Drop hitch |
|---|---:|---:|---:|
| Saw | 3 | 4 | 5 |
| Weld jig | 6 | 8 | 10 |
| Coater | 3 | 4 | 5 |
| Cure oven | 12 | 12 | 12 |
| Fit gauge | 3 | 4 | 5 |

```mermaid
flowchart TD
  p0(["Cross tube"])
  p1(["Formed mounting plates and receiver"])
  p2(["Powder"])
  s0["Saw"]
  p0 --> s0
  s1["Weld jig"]
  s0 --> s1
  p1 --> s1
  s2["Coater"]
  s1 --> s2
  p2 --> s2
  s3["Cure oven"]
  s2 --> s3
  s4["Fit gauge"]
  s3 --> s4
  s4 --> QA[Release inspector] --> Dispatch[Pack and load]
```

## Bench work

| Station | Seal kit |
|---|---:|
| Assembly | 4 |
| Test | 2 |

```mermaid
flowchart TD
  p0(["Seal"])
  p1(["Sleeve"])
  s0["Assembly"]
  p0 --> s0
  p1 --> s0
  s1["Test"]
  s0 --> s1
  s1 --> QA[Release inspector] --> Dispatch[Pack and load]
```
