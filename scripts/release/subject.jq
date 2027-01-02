.predicateType == $type and
(.predicate | type == "object" and length > 0) and
(.subject | type == "array" and length > 0) and
all(.subject[]; (.name | type == "string" and length > 0) and .digest.sha256 == $digest)
