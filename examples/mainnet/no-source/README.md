# Empty lint directory for mainnet measurement configs

The configs in `examples/mainnet/` measure realms whose source is not in this
repository. `realm.dir` must name a directory, so these configs point here.
This folder holds no `.gno` files, so lint finds nothing to report. That is
honest: the tool did not lint source it does not have.
