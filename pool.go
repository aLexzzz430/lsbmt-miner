package main

import "errors"

const publicSeed uint64 = 0xd45b1332aec550d3
const groupCount = 270000000000 / 256

// poolQ returns the integer numerator. Divide by 32768 before the tensor scale.
func poolQ(group uint64, slot int) int64 {
	z := publicSeed + 256*group + uint64(slot)
	z += 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z ^= z >> 31
	return int64(slot-128)*256 + int64(z>>56)
}

func checkGenesisPool(p *Pool) error {
	if p.Fraction != 15 || len(p.GroupIDs) != len(p.Groups) || len(p.Groups) < 2 || len(p.Groups) > 3 {
		return errors.New("创世池分组不符")
	}
	for j, group := range p.GroupIDs {
		if group >= groupCount || len(p.Groups[j]) != 256 {
			return errors.New("创世池地址无效")
		}
		for slot, v := range p.Groups[j] {
			if v != poolQ(group, slot) {
				return errors.New("候选与 27B 创世池不符")
			}
		}
	}
	return nil
}
