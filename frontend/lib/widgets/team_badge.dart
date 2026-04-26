import 'package:flutter/material.dart';

class TeamBadge extends StatelessWidget {
  const TeamBadge({
    required this.name,
    this.logoUrl = '',
    this.alignEnd = false,
    super.key,
  });

  final String name;
  final String logoUrl;
  final bool alignEnd;

  @override
  Widget build(BuildContext context) {
    final avatar = CircleAvatar(
      radius: 22,
      backgroundColor: Theme.of(context).colorScheme.secondaryContainer,
      foregroundImage: logoUrl.isEmpty ? null : NetworkImage(logoUrl),
      child: logoUrl.isEmpty ? const Icon(Icons.groups_2_outlined) : null,
    );

    final label = Expanded(
      child: Text(
        name,
        maxLines: 2,
        overflow: TextOverflow.ellipsis,
        textAlign: alignEnd ? TextAlign.end : TextAlign.start,
        style: Theme.of(context).textTheme.titleMedium,
      ),
    );

    return Row(
      mainAxisAlignment: alignEnd
          ? MainAxisAlignment.end
          : MainAxisAlignment.start,
      children: alignEnd
          ? [label, const SizedBox(width: 10), avatar]
          : [avatar, const SizedBox(width: 10), label],
    );
  }
}
