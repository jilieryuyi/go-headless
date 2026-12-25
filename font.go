package goheadless

import (
 "encoding/binary"
 "errors"
 "fmt"
)

// FontTable describes a table in a single-face SFNT font.
type FontTable struct { Offset, Length uint32 }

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
 for i:=0;i<count;i++ {
  entry:=data[12+i*16:12+(i+1)*16]
  tag:=string(entry[:4])
  off:=binary.BigEndian.Uint32(entry[8:12])
  size:=binary.BigEndian.Uint32(entry[12:16])
  if uint64(off)<uint64(end) || uint64(off)+uint64(size)>uint64(len(data)) {return nil,fmt.Errorf("goheadless: font table %q out of bounds",tag)}
  if _,ok:=tables[tag];ok{return nil,fmt.Errorf("goheadless: duplicate font table %q",tag)}
  tables[tag]=FontTable{Offset:off,Length:size}
 }
 return &FontContainer{data:append([]byte(nil),data...),tables:tables},nil
}

// Table returns a copy so callers cannot mutate the stored font.
func (f *FontContainer) Table(tag string) ([]byte,bool) {
 if f==nil{return nil,false}
 t,ok:=f.tables[tag];if !ok{return nil,false}
 return append([]byte(nil),f.data[int(t.Offset):int(uint64(t.Offset)+uint64(t.Length))]...),true
}
