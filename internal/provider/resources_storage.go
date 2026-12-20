package provider

var storageReady = states{path: "state", ready: []string{"STORAGE_STATE_READY"}, failed: []string{"STORAGE_STATE_FAILED"}}

func storageState() Attr {
	return Attr{Name: "state", Kind: String, Computed: true, Enum: "STORAGE_STATE_", Desc: "pending, ready, deleting or failed."}
}

func diskResource() *Resource {
	return standard(Spec{
		Name:    "disk",
		Desc:    "A block disk in a zone. Attach it to an instance with attached_disks of adatage_instance, or boot an instance from it with boot_disk.",
		Service: svcDisk, Noun: "Disk", Field: "disk", IDField: "diskId", Ready: storageReady,
		Attrs: []Attr{
			idAttr("diskId"),
			{Name: "zone", Kind: String, Required: true, ForceNew: true, Desc: "The zone, for example eu-central-01a."},
			nameAttr("The name of the disk, unique in the project: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "size_gib", Kind: Int, Required: true, Path: "sizeGib", Desc: "The size in GiB. A disk can grow but never shrink."},
			{Name: "source_image_id", Kind: String, Optional: true, ForceNew: true, Path: "sourceImageId", Desc: "An image to fill the disk from; without one or a snapshot the disk is blank."},
			{Name: "source_snapshot_id", Kind: String, Optional: true, ForceNew: true, Path: "sourceSnapshotId", Desc: "A snapshot to fill the disk from."},
			{Name: "attached_instance_id", Kind: String, Computed: true, Path: "attachedInstanceId", Desc: "The instance the disk is attached to, if any."},
			storageState(),
			etagAttr(),
			createdAttr(),
		},
	})
}

func imageResource() *Resource {
	return standard(Spec{
		Name:    "image",
		Desc:    "A custom image of the project, imported from a web address. A worker downloads it, checks it and converts it, and the resource is ready when that is done. Public images are found with the adatage_image data source.",
		Service: svcImage, Noun: "Image", Field: "image", IDField: "imageId", Ready: storageReady,
		Attrs: []Attr{
			idAttr("imageId"),
			nameAttr("The name of the image, unique in the project: lowercase letters, numbers and hyphens."),
			{Name: "family", Kind: String, Optional: true, Desc: "A family groups the versions of an image; the newest ready image of a family is what a family lookup finds."},
			descriptionAttr(),
			labelsAttr(),
			{Name: "os_type", Kind: String, Required: true, ForceNew: true, Path: "osType", Enum: "OS_TYPE_", Desc: "linux, windows or other."},
			{Name: "architecture", Kind: String, Optional: true, Computed: true, Stable: true, ForceNew: true, Enum: "ARCHITECTURE_", Desc: "x86_64 (the default)."},
			{Name: "source_url", Kind: String, Required: true, ForceNew: true, Path: "sourceUrl", Desc: "The https address of the image file: qcow2, raw or a compressed form of them."},
			{Name: "checksum", Kind: String, Optional: true, ForceNew: true, Desc: "The checksum the downloaded file must have, such as sha256:..."},
			{Name: "min_disk_gib", Kind: Int, Optional: true, Computed: true, Stable: true, ForceNew: true, Path: "minDiskGib", Desc: "The smallest disk the image fits on."},
			{Name: "size_gib", Kind: Int, Computed: true, Path: "sizeGib"},
			{Name: "public", Kind: Bool, Computed: true},
			storageState(),
			etagAttr(),
			createdAttr(),
		},
	})
}

func snapshotResource() *Resource {
	return standard(Spec{
		Name:    "snapshot",
		Desc:    "A snapshot of a disk. New disks and boot disks can be made from it.",
		Service: svcSnapshot, Noun: "Snapshot", Field: "snapshot", IDField: "snapshotId", Ready: storageReady,
		Attrs: []Attr{
			idAttr("snapshotId"),
			{Name: "source_disk_id", Kind: String, Required: true, ForceNew: true, Path: "sourceDiskId", Desc: "The disk to take the snapshot of."},
			nameAttr("The name of the snapshot, unique in the project: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "zone", Kind: String, Computed: true, Stable: true},
			{Name: "size_gib", Kind: Int, Computed: true, Stable: true, Path: "sizeGib"},
			storageState(),
			etagAttr(),
			createdAttr(),
		},
	})
}
