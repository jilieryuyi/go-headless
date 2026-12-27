package goheadless

import (
 "encoding/binary"
 "errors"
 "fmt"
 "sort"
)

// FontTable describes a table in a single-face SFNT font.
type FontTable struct { Offset, Length uint32 }

type fontTableRange struct { tag string; start, end uint32 }

// FontContainer owns a copy of a TrueType or OpenType SFNT container.
// Inspection validates the directory, not the contents of individual tables.
type FontContainer struct {
 data []byte
 tables map[string]FontTable
}

// ParseFontContainer accepts single-face TrueType and OpenType fonts.
// Collections and compressed web fonts are not supported.
func ParseFontContainer(data []byte) (*FontContainer,error) {
 if len(data)<12 || len(data)>64*1024*1024 {return nil,errors.New("goheadless: invalid font size")}
 signature:=string(data[:4])
 if signature!="\x00\x01\x00\x00" && signature!="OTTO" {return nil,errors.New("goheadless: unsupported font signature")}
 count:=int(binary.BigEndian.Uint16(data[4:6]))
 if count==0 || count>4096 || count>(len(data)-12)/16 {return nil,errors.New("goheadless: invalid font table directory")}
 end:=12+count*16
 tables:=make(map[string]FontTable,count)
 ranges:=make([]fontTableRange,0,count)
 for i:=0;i<count;i++ {
  entry:=data[12+i*16:12+(i+1)*16]
  tag:=string(entry[:4])
  off:=binary.BigEndian.Uint32(entry[8:12])
  size:=binary.BigEndian.Uint32(entry[12:16])
  if uint64(off)<uint64(end) || uint64(off)+uint64(size)>uint64(len(data)) {return nil,fmt.Errorf("goheadless: font table %q out of bounds",tag)}
  if _,ok:=tables[tag];ok{return nil,fmt.Errorf("goheadless: duplicate font table %q",tag)}
  tables[tag]=FontTable{Offset:off,Length:size}
  if size>0 { ranges=append(ranges,fontTableRange{tag:tag,start:off,end:off+size}) }
 }
 sort.Slice(ranges,func(i,j int)bool {
  if ranges[i].start==ranges[j].start { return ranges[i].end<ranges[j].end }
  return ranges[i].start<ranges[j].start
 })
 for i:=1;i<len(ranges);i++ {
  previous,current:=ranges[i-1],ranges[i]
  if current.start<previous.end && (current.start!=previous.start || current.end!=previous.end) {
   return nil,fmt.Errorf("goheadless: font tables %q and %q overlap",previous.tag,current.tag)
  }
 }
 return &FontContainer{data:append([]byte(nil),data...),tables:tables},nil
}

// Table returns a copy so callers cannot mutate the stored font.
func (f *FontContainer) Table(tag string) ([]byte, bool) {
	if f == nil {
		return nil, false
	}
	t, ok := f.tables[tag]
	if !ok {
		return nil, false
	}
	start := uint64(t.Offset)
	length := uint64(t.Length)
	dataLength := uint64(len(f.data))
	// Validate the range without adding offset+length, which could overflow.
	// Malformed table directories must not panic callers that inspect tables.
	if start > dataLength || length > dataLength-start {
		return nil, false
	}
	return append([]byte(nil), f.data[int(start):int(start+length)]...), true
}
