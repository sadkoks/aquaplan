package aquariumv1

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	reflect "reflect"
	sync "sync"
)

const (
	// Verify that this generated code is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// Verify that runtime/protoimpl is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type Tank struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Id           string        `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	OwnerId      string        `protobuf:"bytes,2,opt,name=owner_id,json=ownerId,proto3" json:"owner_id,omitempty"`
	Name         string        `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	VolumeLiters float64       `protobuf:"fixed64,4,opt,name=volume_liters,json=volumeLiters,proto3" json:"volume_liters,omitempty"`
	TankType     string        `protobuf:"bytes,5,opt,name=tank_type,json=tankType,proto3" json:"tank_type,omitempty"`
	ShardIndex   int32         `protobuf:"varint,6,opt,name=shard_index,json=shardIndex,proto3" json:"shard_index,omitempty"`
	Inhabitants  []*Inhabitant `protobuf:"bytes,7,rep,name=inhabitants,proto3" json:"inhabitants,omitempty"`
}

func (x *Tank) Reset() {
	*x = Tank{}
	if protoimpl.UnsafeEnabled {
		mi := &file_aquarium_v1_aquarium_proto_msgTypes[0]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *Tank) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Tank) ProtoMessage() {}

func (x *Tank) ProtoReflect() protoreflect.Message {
	mi := &file_aquarium_v1_aquarium_proto_msgTypes[0]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use Tank.ProtoReflect.Descriptor instead.
func (*Tank) Descriptor() ([]byte, []int) {
	return file_aquarium_v1_aquarium_proto_rawDescGZIP(), []int{0}
}

func (x *Tank) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Tank) GetOwnerId() string {
	if x != nil {
		return x.OwnerId
	}
	return ""
}

func (x *Tank) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Tank) GetVolumeLiters() float64 {
	if x != nil {
		return x.VolumeLiters
	}
	return 0
}

func (x *Tank) GetTankType() string {
	if x != nil {
		return x.TankType
	}
	return ""
}

func (x *Tank) GetShardIndex() int32 {
	if x != nil {
		return x.ShardIndex
	}
	return 0
}

func (x *Tank) GetInhabitants() []*Inhabitant {
	if x != nil {
		return x.Inhabitants
	}
	return nil
}

type Inhabitant struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Id      string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Species string `protobuf:"bytes,2,opt,name=species,proto3" json:"species,omitempty"`
	Count   int32  `protobuf:"varint,3,opt,name=count,proto3" json:"count,omitempty"`
	Notes   string `protobuf:"bytes,4,opt,name=notes,proto3" json:"notes,omitempty"`
}

func (x *Inhabitant) Reset() {
	*x = Inhabitant{}
	if protoimpl.UnsafeEnabled {
		mi := &file_aquarium_v1_aquarium_proto_msgTypes[1]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *Inhabitant) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Inhabitant) ProtoMessage() {}

func (x *Inhabitant) ProtoReflect() protoreflect.Message {
	mi := &file_aquarium_v1_aquarium_proto_msgTypes[1]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use Inhabitant.ProtoReflect.Descriptor instead.
func (*Inhabitant) Descriptor() ([]byte, []int) {
	return file_aquarium_v1_aquarium_proto_rawDescGZIP(), []int{1}
}

func (x *Inhabitant) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Inhabitant) GetSpecies() string {
	if x != nil {
		return x.Species
	}
	return ""
}

func (x *Inhabitant) GetCount() int32 {
	if x != nil {
		return x.Count
	}
	return 0
}

func (x *Inhabitant) GetNotes() string {
	if x != nil {
		return x.Notes
	}
	return ""
}

type GetTankRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Id string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
}

func (x *GetTankRequest) Reset() {
	*x = GetTankRequest{}
	if protoimpl.UnsafeEnabled {
		mi := &file_aquarium_v1_aquarium_proto_msgTypes[2]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *GetTankRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetTankRequest) ProtoMessage() {}

func (x *GetTankRequest) ProtoReflect() protoreflect.Message {
	mi := &file_aquarium_v1_aquarium_proto_msgTypes[2]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetTankRequest.ProtoReflect.Descriptor instead.
func (*GetTankRequest) Descriptor() ([]byte, []int) {
	return file_aquarium_v1_aquarium_proto_rawDescGZIP(), []int{2}
}

func (x *GetTankRequest) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

type GetTankResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Tank *Tank `protobuf:"bytes,1,opt,name=tank,proto3" json:"tank,omitempty"`
}

func (x *GetTankResponse) Reset() {
	*x = GetTankResponse{}
	if protoimpl.UnsafeEnabled {
		mi := &file_aquarium_v1_aquarium_proto_msgTypes[3]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *GetTankResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetTankResponse) ProtoMessage() {}

func (x *GetTankResponse) ProtoReflect() protoreflect.Message {
	mi := &file_aquarium_v1_aquarium_proto_msgTypes[3]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetTankResponse.ProtoReflect.Descriptor instead.
func (*GetTankResponse) Descriptor() ([]byte, []int) {
	return file_aquarium_v1_aquarium_proto_rawDescGZIP(), []int{3}
}

func (x *GetTankResponse) GetTank() *Tank {
	if x != nil {
		return x.Tank
	}
	return nil
}

type ListTanksRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	OwnerId string `protobuf:"bytes,1,opt,name=owner_id,json=ownerId,proto3" json:"owner_id,omitempty"`
}

func (x *ListTanksRequest) Reset() {
	*x = ListTanksRequest{}
	if protoimpl.UnsafeEnabled {
		mi := &file_aquarium_v1_aquarium_proto_msgTypes[4]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *ListTanksRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListTanksRequest) ProtoMessage() {}

func (x *ListTanksRequest) ProtoReflect() protoreflect.Message {
	mi := &file_aquarium_v1_aquarium_proto_msgTypes[4]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use ListTanksRequest.ProtoReflect.Descriptor instead.
func (*ListTanksRequest) Descriptor() ([]byte, []int) {
	return file_aquarium_v1_aquarium_proto_rawDescGZIP(), []int{4}
}

func (x *ListTanksRequest) GetOwnerId() string {
	if x != nil {
		return x.OwnerId
	}
	return ""
}

type ListTanksResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Tanks []*Tank `protobuf:"bytes,1,rep,name=tanks,proto3" json:"tanks,omitempty"`
}

func (x *ListTanksResponse) Reset() {
	*x = ListTanksResponse{}
	if protoimpl.UnsafeEnabled {
		mi := &file_aquarium_v1_aquarium_proto_msgTypes[5]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *ListTanksResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListTanksResponse) ProtoMessage() {}

func (x *ListTanksResponse) ProtoReflect() protoreflect.Message {
	mi := &file_aquarium_v1_aquarium_proto_msgTypes[5]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use ListTanksResponse.ProtoReflect.Descriptor instead.
func (*ListTanksResponse) Descriptor() ([]byte, []int) {
	return file_aquarium_v1_aquarium_proto_rawDescGZIP(), []int{5}
}

func (x *ListTanksResponse) GetTanks() []*Tank {
	if x != nil {
		return x.Tanks
	}
	return nil
}

type GetShardRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	AquariumId string `protobuf:"bytes,1,opt,name=aquarium_id,json=aquariumId,proto3" json:"aquarium_id,omitempty"`
}

func (x *GetShardRequest) Reset() {
	*x = GetShardRequest{}
	if protoimpl.UnsafeEnabled {
		mi := &file_aquarium_v1_aquarium_proto_msgTypes[6]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *GetShardRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetShardRequest) ProtoMessage() {}

func (x *GetShardRequest) ProtoReflect() protoreflect.Message {
	mi := &file_aquarium_v1_aquarium_proto_msgTypes[6]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetShardRequest.ProtoReflect.Descriptor instead.
func (*GetShardRequest) Descriptor() ([]byte, []int) {
	return file_aquarium_v1_aquarium_proto_rawDescGZIP(), []int{6}
}

func (x *GetShardRequest) GetAquariumId() string {
	if x != nil {
		return x.AquariumId
	}
	return ""
}

type GetShardResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	AquariumId string `protobuf:"bytes,1,opt,name=aquarium_id,json=aquariumId,proto3" json:"aquarium_id,omitempty"`
	ShardIndex int32  `protobuf:"varint,2,opt,name=shard_index,json=shardIndex,proto3" json:"shard_index,omitempty"`
	ShardCount int32  `protobuf:"varint,3,opt,name=shard_count,json=shardCount,proto3" json:"shard_count,omitempty"`
	Algorithm  string `protobuf:"bytes,4,opt,name=algorithm,proto3" json:"algorithm,omitempty"`
}

func (x *GetShardResponse) Reset() {
	*x = GetShardResponse{}
	if protoimpl.UnsafeEnabled {
		mi := &file_aquarium_v1_aquarium_proto_msgTypes[7]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *GetShardResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetShardResponse) ProtoMessage() {}

func (x *GetShardResponse) ProtoReflect() protoreflect.Message {
	mi := &file_aquarium_v1_aquarium_proto_msgTypes[7]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetShardResponse.ProtoReflect.Descriptor instead.
func (*GetShardResponse) Descriptor() ([]byte, []int) {
	return file_aquarium_v1_aquarium_proto_rawDescGZIP(), []int{7}
}

func (x *GetShardResponse) GetAquariumId() string {
	if x != nil {
		return x.AquariumId
	}
	return ""
}

func (x *GetShardResponse) GetShardIndex() int32 {
	if x != nil {
		return x.ShardIndex
	}
	return 0
}

func (x *GetShardResponse) GetShardCount() int32 {
	if x != nil {
		return x.ShardCount
	}
	return 0
}

func (x *GetShardResponse) GetAlgorithm() string {
	if x != nil {
		return x.Algorithm
	}
	return ""
}

var File_aquarium_v1_aquarium_proto protoreflect.FileDescriptor

var file_aquarium_v1_aquarium_proto_rawDesc = []byte{
	0x0a, 0x1a, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x2f, 0x76, 0x31, 0x2f, 0x61, 0x71,
	0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x2e, 0x70, 0x72, 0x6f, 0x74, 0x6f, 0x12, 0x0b, 0x61, 0x71,
	0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x2e, 0x76, 0x31, 0x22, 0xe3, 0x01, 0x0a, 0x04, 0x54, 0x61,
	0x6e, 0x6b, 0x12, 0x0e, 0x0a, 0x02, 0x69, 0x64, 0x18, 0x01, 0x20, 0x01, 0x28, 0x09, 0x52, 0x02,
	0x69, 0x64, 0x12, 0x19, 0x0a, 0x08, 0x6f, 0x77, 0x6e, 0x65, 0x72, 0x5f, 0x69, 0x64, 0x18, 0x02,
	0x20, 0x01, 0x28, 0x09, 0x52, 0x07, 0x6f, 0x77, 0x6e, 0x65, 0x72, 0x49, 0x64, 0x12, 0x12, 0x0a,
	0x04, 0x6e, 0x61, 0x6d, 0x65, 0x18, 0x03, 0x20, 0x01, 0x28, 0x09, 0x52, 0x04, 0x6e, 0x61, 0x6d,
	0x65, 0x12, 0x23, 0x0a, 0x0d, 0x76, 0x6f, 0x6c, 0x75, 0x6d, 0x65, 0x5f, 0x6c, 0x69, 0x74, 0x65,
	0x72, 0x73, 0x18, 0x04, 0x20, 0x01, 0x28, 0x01, 0x52, 0x0c, 0x76, 0x6f, 0x6c, 0x75, 0x6d, 0x65,
	0x4c, 0x69, 0x74, 0x65, 0x72, 0x73, 0x12, 0x1b, 0x0a, 0x09, 0x74, 0x61, 0x6e, 0x6b, 0x5f, 0x74,
	0x79, 0x70, 0x65, 0x18, 0x05, 0x20, 0x01, 0x28, 0x09, 0x52, 0x08, 0x74, 0x61, 0x6e, 0x6b, 0x54,
	0x79, 0x70, 0x65, 0x12, 0x1f, 0x0a, 0x0b, 0x73, 0x68, 0x61, 0x72, 0x64, 0x5f, 0x69, 0x6e, 0x64,
	0x65, 0x78, 0x18, 0x06, 0x20, 0x01, 0x28, 0x05, 0x52, 0x0a, 0x73, 0x68, 0x61, 0x72, 0x64, 0x49,
	0x6e, 0x64, 0x65, 0x78, 0x12, 0x39, 0x0a, 0x0b, 0x69, 0x6e, 0x68, 0x61, 0x62, 0x69, 0x74, 0x61,
	0x6e, 0x74, 0x73, 0x18, 0x07, 0x20, 0x03, 0x28, 0x0b, 0x32, 0x17, 0x2e, 0x61, 0x71, 0x75, 0x61,
	0x72, 0x69, 0x75, 0x6d, 0x2e, 0x76, 0x31, 0x2e, 0x49, 0x6e, 0x68, 0x61, 0x62, 0x69, 0x74, 0x61,
	0x6e, 0x74, 0x52, 0x0b, 0x69, 0x6e, 0x68, 0x61, 0x62, 0x69, 0x74, 0x61, 0x6e, 0x74, 0x73, 0x22,
	0x62, 0x0a, 0x0a, 0x49, 0x6e, 0x68, 0x61, 0x62, 0x69, 0x74, 0x61, 0x6e, 0x74, 0x12, 0x0e, 0x0a,
	0x02, 0x69, 0x64, 0x18, 0x01, 0x20, 0x01, 0x28, 0x09, 0x52, 0x02, 0x69, 0x64, 0x12, 0x18, 0x0a,
	0x07, 0x73, 0x70, 0x65, 0x63, 0x69, 0x65, 0x73, 0x18, 0x02, 0x20, 0x01, 0x28, 0x09, 0x52, 0x07,
	0x73, 0x70, 0x65, 0x63, 0x69, 0x65, 0x73, 0x12, 0x14, 0x0a, 0x05, 0x63, 0x6f, 0x75, 0x6e, 0x74,
	0x18, 0x03, 0x20, 0x01, 0x28, 0x05, 0x52, 0x05, 0x63, 0x6f, 0x75, 0x6e, 0x74, 0x12, 0x14, 0x0a,
	0x05, 0x6e, 0x6f, 0x74, 0x65, 0x73, 0x18, 0x04, 0x20, 0x01, 0x28, 0x09, 0x52, 0x05, 0x6e, 0x6f,
	0x74, 0x65, 0x73, 0x22, 0x20, 0x0a, 0x0e, 0x47, 0x65, 0x74, 0x54, 0x61, 0x6e, 0x6b, 0x52, 0x65,
	0x71, 0x75, 0x65, 0x73, 0x74, 0x12, 0x0e, 0x0a, 0x02, 0x69, 0x64, 0x18, 0x01, 0x20, 0x01, 0x28,
	0x09, 0x52, 0x02, 0x69, 0x64, 0x22, 0x38, 0x0a, 0x0f, 0x47, 0x65, 0x74, 0x54, 0x61, 0x6e, 0x6b,
	0x52, 0x65, 0x73, 0x70, 0x6f, 0x6e, 0x73, 0x65, 0x12, 0x25, 0x0a, 0x04, 0x74, 0x61, 0x6e, 0x6b,
	0x18, 0x01, 0x20, 0x01, 0x28, 0x0b, 0x32, 0x11, 0x2e, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75,
	0x6d, 0x2e, 0x76, 0x31, 0x2e, 0x54, 0x61, 0x6e, 0x6b, 0x52, 0x04, 0x74, 0x61, 0x6e, 0x6b, 0x22,
	0x2d, 0x0a, 0x10, 0x4c, 0x69, 0x73, 0x74, 0x54, 0x61, 0x6e, 0x6b, 0x73, 0x52, 0x65, 0x71, 0x75,
	0x65, 0x73, 0x74, 0x12, 0x19, 0x0a, 0x08, 0x6f, 0x77, 0x6e, 0x65, 0x72, 0x5f, 0x69, 0x64, 0x18,
	0x01, 0x20, 0x01, 0x28, 0x09, 0x52, 0x07, 0x6f, 0x77, 0x6e, 0x65, 0x72, 0x49, 0x64, 0x22, 0x3c,
	0x0a, 0x11, 0x4c, 0x69, 0x73, 0x74, 0x54, 0x61, 0x6e, 0x6b, 0x73, 0x52, 0x65, 0x73, 0x70, 0x6f,
	0x6e, 0x73, 0x65, 0x12, 0x27, 0x0a, 0x05, 0x74, 0x61, 0x6e, 0x6b, 0x73, 0x18, 0x01, 0x20, 0x03,
	0x28, 0x0b, 0x32, 0x11, 0x2e, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x2e, 0x76, 0x31,
	0x2e, 0x54, 0x61, 0x6e, 0x6b, 0x52, 0x05, 0x74, 0x61, 0x6e, 0x6b, 0x73, 0x22, 0x32, 0x0a, 0x0f,
	0x47, 0x65, 0x74, 0x53, 0x68, 0x61, 0x72, 0x64, 0x52, 0x65, 0x71, 0x75, 0x65, 0x73, 0x74, 0x12,
	0x1f, 0x0a, 0x0b, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x5f, 0x69, 0x64, 0x18, 0x01,
	0x20, 0x01, 0x28, 0x09, 0x52, 0x0a, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x49, 0x64,
	0x22, 0x93, 0x01, 0x0a, 0x10, 0x47, 0x65, 0x74, 0x53, 0x68, 0x61, 0x72, 0x64, 0x52, 0x65, 0x73,
	0x70, 0x6f, 0x6e, 0x73, 0x65, 0x12, 0x1f, 0x0a, 0x0b, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75,
	0x6d, 0x5f, 0x69, 0x64, 0x18, 0x01, 0x20, 0x01, 0x28, 0x09, 0x52, 0x0a, 0x61, 0x71, 0x75, 0x61,
	0x72, 0x69, 0x75, 0x6d, 0x49, 0x64, 0x12, 0x1f, 0x0a, 0x0b, 0x73, 0x68, 0x61, 0x72, 0x64, 0x5f,
	0x69, 0x6e, 0x64, 0x65, 0x78, 0x18, 0x02, 0x20, 0x01, 0x28, 0x05, 0x52, 0x0a, 0x73, 0x68, 0x61,
	0x72, 0x64, 0x49, 0x6e, 0x64, 0x65, 0x78, 0x12, 0x1f, 0x0a, 0x0b, 0x73, 0x68, 0x61, 0x72, 0x64,
	0x5f, 0x63, 0x6f, 0x75, 0x6e, 0x74, 0x18, 0x03, 0x20, 0x01, 0x28, 0x05, 0x52, 0x0a, 0x73, 0x68,
	0x61, 0x72, 0x64, 0x43, 0x6f, 0x75, 0x6e, 0x74, 0x12, 0x1c, 0x0a, 0x09, 0x61, 0x6c, 0x67, 0x6f,
	0x72, 0x69, 0x74, 0x68, 0x6d, 0x18, 0x04, 0x20, 0x01, 0x28, 0x09, 0x52, 0x09, 0x61, 0x6c, 0x67,
	0x6f, 0x72, 0x69, 0x74, 0x68, 0x6d, 0x32, 0xec, 0x01, 0x0a, 0x0f, 0x41, 0x71, 0x75, 0x61, 0x72,
	0x69, 0x75, 0x6d, 0x53, 0x65, 0x72, 0x76, 0x69, 0x63, 0x65, 0x12, 0x44, 0x0a, 0x07, 0x47, 0x65,
	0x74, 0x54, 0x61, 0x6e, 0x6b, 0x12, 0x1b, 0x2e, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d,
	0x2e, 0x76, 0x31, 0x2e, 0x47, 0x65, 0x74, 0x54, 0x61, 0x6e, 0x6b, 0x52, 0x65, 0x71, 0x75, 0x65,
	0x73, 0x74, 0x1a, 0x1c, 0x2e, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x2e, 0x76, 0x31,
	0x2e, 0x47, 0x65, 0x74, 0x54, 0x61, 0x6e, 0x6b, 0x52, 0x65, 0x73, 0x70, 0x6f, 0x6e, 0x73, 0x65,
	0x12, 0x4a, 0x0a, 0x09, 0x4c, 0x69, 0x73, 0x74, 0x54, 0x61, 0x6e, 0x6b, 0x73, 0x12, 0x1d, 0x2e,
	0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x2e, 0x76, 0x31, 0x2e, 0x4c, 0x69, 0x73, 0x74,
	0x54, 0x61, 0x6e, 0x6b, 0x73, 0x52, 0x65, 0x71, 0x75, 0x65, 0x73, 0x74, 0x1a, 0x1e, 0x2e, 0x61,
	0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x2e, 0x76, 0x31, 0x2e, 0x4c, 0x69, 0x73, 0x74, 0x54,
	0x61, 0x6e, 0x6b, 0x73, 0x52, 0x65, 0x73, 0x70, 0x6f, 0x6e, 0x73, 0x65, 0x12, 0x47, 0x0a, 0x08,
	0x47, 0x65, 0x74, 0x53, 0x68, 0x61, 0x72, 0x64, 0x12, 0x1c, 0x2e, 0x61, 0x71, 0x75, 0x61, 0x72,
	0x69, 0x75, 0x6d, 0x2e, 0x76, 0x31, 0x2e, 0x47, 0x65, 0x74, 0x53, 0x68, 0x61, 0x72, 0x64, 0x52,
	0x65, 0x71, 0x75, 0x65, 0x73, 0x74, 0x1a, 0x1d, 0x2e, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75,
	0x6d, 0x2e, 0x76, 0x31, 0x2e, 0x47, 0x65, 0x74, 0x53, 0x68, 0x61, 0x72, 0x64, 0x52, 0x65, 0x73,
	0x70, 0x6f, 0x6e, 0x73, 0x65, 0x42, 0x43, 0x5a, 0x41, 0x67, 0x69, 0x74, 0x68, 0x75, 0x62, 0x2e,
	0x63, 0x6f, 0x6d, 0x2f, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x63, 0x61, 0x72, 0x65,
	0x2f, 0x70, 0x6c, 0x61, 0x6e, 0x6e, 0x65, 0x72, 0x2f, 0x69, 0x6e, 0x74, 0x65, 0x72, 0x6e, 0x61,
	0x6c, 0x2f, 0x70, 0x62, 0x2f, 0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x76, 0x31, 0x3b,
	0x61, 0x71, 0x75, 0x61, 0x72, 0x69, 0x75, 0x6d, 0x76, 0x31, 0x62, 0x06, 0x70, 0x72, 0x6f, 0x74,
	0x6f, 0x33,
}

var (
	file_aquarium_v1_aquarium_proto_rawDescOnce sync.Once
	file_aquarium_v1_aquarium_proto_rawDescData = file_aquarium_v1_aquarium_proto_rawDesc
)

func file_aquarium_v1_aquarium_proto_rawDescGZIP() []byte {
	file_aquarium_v1_aquarium_proto_rawDescOnce.Do(func() {
		file_aquarium_v1_aquarium_proto_rawDescData = protoimpl.X.CompressGZIP(file_aquarium_v1_aquarium_proto_rawDescData)
	})
	return file_aquarium_v1_aquarium_proto_rawDescData
}

var file_aquarium_v1_aquarium_proto_msgTypes = make([]protoimpl.MessageInfo, 8)
var file_aquarium_v1_aquarium_proto_goTypes = []any{
	(*Tank)(nil),              // 0: aquarium.v1.Tank
	(*Inhabitant)(nil),        // 1: aquarium.v1.Inhabitant
	(*GetTankRequest)(nil),    // 2: aquarium.v1.GetTankRequest
	(*GetTankResponse)(nil),   // 3: aquarium.v1.GetTankResponse
	(*ListTanksRequest)(nil),  // 4: aquarium.v1.ListTanksRequest
	(*ListTanksResponse)(nil), // 5: aquarium.v1.ListTanksResponse
	(*GetShardRequest)(nil),   // 6: aquarium.v1.GetShardRequest
	(*GetShardResponse)(nil),  // 7: aquarium.v1.GetShardResponse
}
var file_aquarium_v1_aquarium_proto_depIdxs = []int32{
	1, // 0: aquarium.v1.Tank.inhabitants:type_name -> aquarium.v1.Inhabitant
	0, // 1: aquarium.v1.GetTankResponse.tank:type_name -> aquarium.v1.Tank
	0, // 2: aquarium.v1.ListTanksResponse.tanks:type_name -> aquarium.v1.Tank
	2, // 3: aquarium.v1.AquariumService.GetTank:input_type -> aquarium.v1.GetTankRequest
	4, // 4: aquarium.v1.AquariumService.ListTanks:input_type -> aquarium.v1.ListTanksRequest
	6, // 5: aquarium.v1.AquariumService.GetShard:input_type -> aquarium.v1.GetShardRequest
	3, // 6: aquarium.v1.AquariumService.GetTank:output_type -> aquarium.v1.GetTankResponse
	5, // 7: aquarium.v1.AquariumService.ListTanks:output_type -> aquarium.v1.ListTanksResponse
	7, // 8: aquarium.v1.AquariumService.GetShard:output_type -> aquarium.v1.GetShardResponse
	6, // [6:9] is the sub-list for method output_type
	3, // [3:6] is the sub-list for method input_type
	3, // [3:3] is the sub-list for extension type_name
	3, // [3:3] is the sub-list for extension extendee
	0, // [0:3] is the sub-list for field type_name
}

func init() { file_aquarium_v1_aquarium_proto_init() }
func file_aquarium_v1_aquarium_proto_init() {
	if File_aquarium_v1_aquarium_proto != nil {
		return
	}
	if !protoimpl.UnsafeEnabled {
		file_aquarium_v1_aquarium_proto_msgTypes[0].Exporter = func(v any, i int) any {
			switch v := v.(*Tank); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_aquarium_v1_aquarium_proto_msgTypes[1].Exporter = func(v any, i int) any {
			switch v := v.(*Inhabitant); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_aquarium_v1_aquarium_proto_msgTypes[2].Exporter = func(v any, i int) any {
			switch v := v.(*GetTankRequest); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_aquarium_v1_aquarium_proto_msgTypes[3].Exporter = func(v any, i int) any {
			switch v := v.(*GetTankResponse); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_aquarium_v1_aquarium_proto_msgTypes[4].Exporter = func(v any, i int) any {
			switch v := v.(*ListTanksRequest); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_aquarium_v1_aquarium_proto_msgTypes[5].Exporter = func(v any, i int) any {
			switch v := v.(*ListTanksResponse); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_aquarium_v1_aquarium_proto_msgTypes[6].Exporter = func(v any, i int) any {
			switch v := v.(*GetShardRequest); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_aquarium_v1_aquarium_proto_msgTypes[7].Exporter = func(v any, i int) any {
			switch v := v.(*GetShardResponse); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: file_aquarium_v1_aquarium_proto_rawDesc,
			NumEnums:      0,
			NumMessages:   8,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_aquarium_v1_aquarium_proto_goTypes,
		DependencyIndexes: file_aquarium_v1_aquarium_proto_depIdxs,
		MessageInfos:      file_aquarium_v1_aquarium_proto_msgTypes,
	}.Build()
	File_aquarium_v1_aquarium_proto = out.File
	file_aquarium_v1_aquarium_proto_rawDesc = nil
	file_aquarium_v1_aquarium_proto_goTypes = nil
	file_aquarium_v1_aquarium_proto_depIdxs = nil
}
