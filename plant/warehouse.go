package plant

const partsRack = "Parts rack"
const goodsRack = "Goods rack"

func facility(kind string) bool {
	switch kind {
	case "Truck dock", "Receiving", "Shipping", "Raw", "Finished", "Wall", "Cart", "Forklift":
		return true
	}
	return false
}
func infrastructure(tool string) bool { return tool == "Kanban board" || facility(tool) }
func rack(kind string) bool           { return kind == partsRack || kind == goodsRack || kind == "WIP rack" }

func (j *Job) partsStore() string {
	if j.PartsBin != "" {
		return j.PartsBin
	}
	return "Raw"
}
func (w *World) countAt() string {
	for i := range w.Market.Jobs {
		j := &w.Market.Jobs[i]
		if j.Count < 0 {
			return j.partsStore()
		}
	}
	return "Raw"
}

// Each reserved inbound pallet keeps its destination space. Pickups release
// that space only when the load leaves the rack, not when a driver is assigned.
func (w *World) rackLoad(key string) int {
	n := 0
	for _, j := range w.Market.Jobs {
		if j.GoodsBin == key && j.RetrievedAt == 0 {
			n += j.Slots
		}
	}
	for _, l := range w.Market.Lots {
		if l.Claim == 0 || len(l.Sources) != 0 || w.Market.Jobs[l.Claim-1].PartsBin != key {
			continue
		}
		switch l.Place {
		case "Store", "Unverified", "Reserved", "Pallet", "Inbound":
			n += l.Qty
		case "Forklift":
			for _, v := range w.Site.Fleet {
				if v.Lot > 0 && v.Destination == "Store" && w.Market.Lots[v.Lot-1].Claim == l.Claim {
					n += l.Qty
				}
			}
		}
	}
	return n
}
func (w *World) storage(kind string, qty int) string {
	capacity := 12
	if kind == goodsRack {
		capacity = 8
	}
	for _, a := range w.Site.Layout {
		if a.Kind == "Finished" && w.Site.Greenfield && kind == goodsRack {
			if a.State == "Live" && w.rackLoad(a.key())+qty <= 2 {
				return a.key()
			}
			continue
		}
		if a.Kind == kind && a.State == "Live" && w.rackLoad(a.key())+qty <= capacity {
			return a.key()
		}
	}
	if kind == partsRack && w.rackLoad("Raw")+qty <= w.Site.Capacity("Raw", "Blank") {
		return "Raw"
	}
	return ""
}

// When a finished warehouse is installed the load must be dropped, then
// collected again after dock space becomes available.
func (w *World) routeGoods(v *Vehicle, j *Job, from string, id int) {
	if j.GoodsBin == "" {
		bin := w.storage(goodsRack, j.Slots)
		spill := false
		if bin == "" && w.Site.Greenfield && w.canSpill(w.Site.asset("Finished")) {
			bin = "Finished"
			spill = true
		}
		if bin == "" {
			w.Portfolio.Wait = "Finished racks full"
			return
		}
		if w.book(v, id, from, bin, "Warehoused") {
			j.GoodsBin = bin
			if spill {
				w.Site.asset(bin).SpillLot = id
			}
		}
		return
	}
	if j.StoredAt == 0 || j.RetrievedAt != 0 || w.Time <= j.StoredAt || w.dockUsed()+j.Slots > w.Portfolio.Staging {
		return
	}
	w.book(v, id, j.GoodsBin, "Shipping", "Carrier staging")
}
