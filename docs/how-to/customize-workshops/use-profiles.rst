.. _how_use_profiles:

.. meta::
   :description: How-to guide on using profiles to add your preferred SDKs,
                 interface connections, and configuration to any workshop.

How to use profiles
===================

.. @tests in tests/docs-how-to/use-profiles/task.yaml

A profile is a fragment of a workshop definition
that you maintain locally,
outside of any project.
Profiles add your preferred SDKs, interface connections, and configuration,
such as coding agents or secret slots,
to any workshop you launch,
without changing the workshop definitions that you share with others.


Create a profile
----------------

To create a profile with a few SDKs,
use :command:`workshop create-profile`:

.. code-block:: console

   $ workshop create-profile --sdks opencode,node/24 my-toolkit

     "my-toolkit" workshop profile created at /home/user/.local/share/workshop/profiles/my-toolkit.yaml

Profiles reside in the :file:`profiles/` subdirectory
of your |ws_markup| data directory,
usually :file:`~/.local/share/workshop/profiles/`.
Each profile is a YAML file named after the profile.
It must be a regular file that you own,
of at most 1 MiB.
It can be a symbolic link to another file in the profiles directory,
but not to a file elsewhere.

A profile uses the syntax of the workshop definition,
so edit it to add more SDKs, plugs, slots, connections, or actions:

.. code-block:: yaml
   :caption: ~/.local/share/workshop/profiles/my-toolkit.yaml

   name: my-toolkit
   sdks:
     - name: opencode
     - name: node
       channel: 24/stable
     - name: system
       slots:
         openai-key:
           interface: secret
           attributes:
             service: openai
             account: work

To set up such secret slots,
see :ref:`how_provide_secrets`.

All fields are optional,
including :samp:`name`;
if set, it must match the name of the profile.
A profile can't include project SDKs, such as :samp:`project-linter`,
or the sketch SDK.


Apply profiles
--------------

To apply profiles when launching a workshop,
list them with the :option:`!--profile` option:

.. code-block:: console

   $ workshop launch --profile=my-toolkit,go dev

The profiles are applied in the order listed,
followed by the workshop definition.
SDKs are installed after the system SDK,
in the order they first appear:
first in the profiles, then in the workshop definition.

A profile named :samp:`default` is applied first
to every workshop you launch or refresh,
if it exists.


Refresh workshops with profiles
-------------------------------

A workshop keeps its profiles:
:command:`workshop refresh` applies them again,
reading their current contents.

To replace the profiles applied to a workshop,
list the new ones with :option:`!--profile`.
To remove them,
use an empty list:

.. code-block:: console

   $ workshop refresh --profile=go dev
   $ workshop refresh --profile= dev

The :samp:`default` profile is still applied,
if it exists.
To stop applying it,
remove or rename the profile.

If a profile applied to a workshop no longer exists,
refreshing the workshop fails
until you select other profiles with :option:`!--profile`.

Actions defined in the profiles of a workshop
are available to :command:`workshop run` as well.


Preview the result
------------------

To print the workshop definition that results from applying the profiles,
without launching or refreshing the workshop,
use the :option:`!--plan` option.
For instance, if the :samp:`dev` workshop definition only lists the :samp:`go` SDK:

.. code-block:: console

   $ workshop launch --profile=my-toolkit --plan dev

     name: dev
     profiles:
         - my-toolkit
     base: ubuntu@24.04
     sdks:
         - name: opencode
         - name: node
           channel: 24/stable
         - name: system
           slots:
             openai-key:
                 attributes:
                     account: work
                     service: openai
                 interface: secret
         - name: go

The :samp:`profiles` field lists the profiles applied to the workshop.
It can't be set in a workshop definition.


Resolve conflicts
-----------------

|ws_markup| merges the profiles and the workshop definition
where possible,
and stops with an error if they conflict:

- The workshop name always comes from the workshop definition.

- :samp:`base`, :samp:`runtime`, :samp:`cpus`, :samp:`memory`, and :samp:`disk`
  may be set in several places only if their values are equal.

- An SDK may be listed in several places only if it comes from the same source,
  such as the SDK Store or a try SDK,
  with the same channel.
  For instance, :samp:`24` and :samp:`24/stable` are the same channel.
  Their plugs and slots are merged;
  a plug or slot defined in several places must have the same definition.

- Connections are merged,
  ignoring duplicates.

- An action defined in several places must have the same script.

To resolve a conflict,
edit the profile or the workshop definition,
or apply different profiles.


See also
--------

Explanation:

- :ref:`exp_workshop_definition`


How-to guides:

- :ref:`how_add_actions`
- :ref:`how_provide_secrets`


Reference:

- :ref:`ref_workshop_create-profile`
- :ref:`ref_workshop_definition`
- :ref:`ref_workshop_launch`
- :ref:`ref_workshop_refresh`
